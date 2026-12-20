//go:build darwin || linux

package management

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
)

type unixPTY struct {
	master    *os.File
	proc      *os.Process
	shellName string
	mu        sync.Mutex
	closed    bool
	done      chan struct{}
	exitCode  int
}

func resolveHostShell() (string, error) {
	candidates := []string{}
	if envShell := strings.TrimSpace(os.Getenv("SHELL")); envShell != "" && filepath.IsAbs(envShell) {
		candidates = append(candidates, envShell)
	}
	candidates = append(candidates, "/bin/zsh", "/bin/bash", "/bin/sh")
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err != nil || info.IsDir() || info.Mode()&0o111 == 0 {
			continue
		}
		return candidate, nil
	}
	return "", errors.New("NO_HOST_SHELL")
}

func filteredShellEnv() []string {
	var env []string
	hasTerm := false
	hasColorTerm := false
	for _, entry := range os.Environ() {
		key, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		upper := strings.ToUpper(key)
		if strings.HasPrefix(upper, "BLACKDAGGER_ACCESS") ||
			strings.HasPrefix(upper, "BLACKDAGGER_ADMIN_ACCESS") ||
			strings.HasPrefix(upper, "BLACKDAGGER_MCP_KEY") ||
			upper == "BD_MCP_TOKEN" {
			continue
		}
		if upper == "TERM" {
			env = append(env, "TERM=xterm-256color")
			hasTerm = true
			continue
		}
		if upper == "COLORTERM" {
			env = append(env, "COLORTERM=truecolor")
			hasColorTerm = true
			continue
		}
		env = append(env, entry)
	}
	if !hasTerm {
		env = append(env, "TERM=xterm-256color")
	}
	if !hasColorTerm {
		env = append(env, "COLORTERM=truecolor")
	}
	env = append(env, "BLACKDAGGER_HOST_SHELL=1")
	return env
}

func startHostPTY(workDir string, cols, rows int) (hostPTY, error) {
	shellPath, err := resolveHostShell()
	if err != nil {
		return nil, err
	}
	master, slave, err := openPlatformPTY()
	if err != nil {
		return nil, err
	}
	cols, rows = clampTerminalSize(cols, rows)
	_ = unix.IoctlSetWinsize(int(master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{
		Row: uint16(rows),
		Col: uint16(cols),
	})
	dir := workDir
	if home, herr := os.UserHomeDir(); herr == nil && strings.TrimSpace(home) != "" {
		if st, serr := os.Stat(home); serr == nil && st.IsDir() {
			dir = home
		}
	}
	if dir == "" {
		dir = "."
	}
	args := []string{shellPath, "-i"}
	if filepath.Base(shellPath) == "zsh" || filepath.Base(shellPath) == "bash" {
		args = []string{shellPath, "-l", "-i"}
	}
	proc, err := os.StartProcess(shellPath, args, &os.ProcAttr{
		Dir:   dir,
		Env:   filteredShellEnv(),
		Files: []*os.File{slave, slave, slave},
		Sys: &syscall.SysProcAttr{
			Setsid:  true,
			Setctty: true,
			Ctty:    0,
		},
	})
	_ = slave.Close()
	if err != nil {
		_ = master.Close()
		return nil, err
	}
	p := &unixPTY{
		master:    master,
		proc:      proc,
		shellName: filepath.Base(shellPath),
		done:      make(chan struct{}),
		exitCode:  -1,
	}
	go func() {
		state, waitErr := proc.Wait()
		if waitErr == nil && state != nil {
			p.exitCode = state.ExitCode()
		}
		close(p.done)
	}()
	return p, nil
}

func (p *unixPTY) Read(buf []byte) (int, error)  { return p.master.Read(buf) }
func (p *unixPTY) Write(buf []byte) (int, error) { return p.master.Write(buf) }
func (p *unixPTY) ShellName() string             { return p.shellName }
func (p *unixPTY) PID() int                      { return p.proc.Pid }

func (p *unixPTY) Resize(cols, rows int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return os.ErrClosed
	}
	cols, rows = clampTerminalSize(cols, rows)
	return unix.IoctlSetWinsize(int(p.master.Fd()), unix.TIOCSWINSZ, &unix.Winsize{
		Row: uint16(rows),
		Col: uint16(cols),
	})
}

func (p *unixPTY) Wait() int {
	<-p.done
	return p.exitCode
}

func (p *unixPTY) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.mu.Unlock()

	if p.proc != nil && p.proc.Pid > 0 {
		// Kill entire session process group so child jobs never leak.
		_ = unix.Kill(-p.proc.Pid, syscall.SIGHUP)
		_ = unix.Kill(-p.proc.Pid, syscall.SIGKILL)
		_ = p.proc.Kill()
	}
	err := p.master.Close()
	<-p.done
	return err
}
