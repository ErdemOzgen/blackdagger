//go:build windows

package management

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modKernel32Shell           = windows.NewLazySystemDLL("kernel32.dll")
	procUpdateProcThreadAttr   = modKernel32Shell.NewProc("UpdateProcThreadAttribute")
)

type windowsConPTY struct {
	hpc       windows.Handle
	inWrite   *os.File
	outRead   *os.File
	proc      windows.Handle
	thread    windows.Handle
	pid       int
	shellName string
	mu        sync.Mutex
	closed    bool
	done      chan struct{}
	exitCode  int
}

func resolveHostShell() (string, error) {
	system32, _ := windows.GetSystemDirectory()
	candidates := []string{}
	if system32 != "" {
		candidates = append(candidates,
			filepath.Join(system32, "WindowsPowerShell", "v1.0", "powershell.exe"),
			filepath.Join(system32, "cmd.exe"),
		)
	}
	if comspec := strings.TrimSpace(os.Getenv("COMSPEC")); comspec != "" {
		candidates = append(candidates, comspec)
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}
	return "", errors.New("NO_HOST_SHELL")
}

func startHostPTY(workDir string, cols, rows int) (hostPTY, error) {
	shellPath, err := resolveHostShell()
	if err != nil {
		return nil, err
	}
	cols, rows = clampTerminalSize(cols, rows)

	var inRead, inWrite, outRead, outWrite windows.Handle
	if err := windows.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		return nil, err
	}
	if err := windows.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		_ = windows.CloseHandle(inRead)
		_ = windows.CloseHandle(inWrite)
		return nil, err
	}

	var hpc windows.Handle
	coord := windows.Coord{X: int16(cols), Y: int16(rows)}
	if err := windows.CreatePseudoConsole(coord, inRead, outWrite, 0, &hpc); err != nil {
		_ = windows.CloseHandle(inRead)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		_ = windows.CloseHandle(outWrite)
		return nil, err
	}
	// Close child-side pipe ends in parent once attached to ConPTY.
	_ = windows.CloseHandle(inRead)
	_ = windows.CloseHandle(outWrite)

	attrList, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		windows.ClosePseudoConsole(hpc)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		return nil, err
	}
	defer attrList.Delete()

	r1, _, callErr := procUpdateProcThreadAttr.Call(
		uintptr(unsafe.Pointer(attrList.List())),
		0,
		windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE,
		uintptr(hpc),
		unsafe.Sizeof(hpc),
		0,
		0,
	)
	if r1 == 0 {
		windows.ClosePseudoConsole(hpc)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		if callErr != nil && callErr != syscall.Errno(0) {
			return nil, callErr
		}
		return nil, errors.New("UpdateProcThreadAttribute failed")
	}

	dir := workDir
	if home, herr := os.UserHomeDir(); herr == nil && strings.TrimSpace(home) != "" {
		dir = home
	}
	app16, err := windows.UTF16PtrFromString(shellPath)
	if err != nil {
		windows.ClosePseudoConsole(hpc)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		return nil, err
	}
	var cmdLine16 *uint16
	if strings.EqualFold(filepath.Base(shellPath), "powershell.exe") {
		cmdLine16, _ = windows.UTF16PtrFromString(`"` + shellPath + `" -NoLogo`)
	}
	var dir16 *uint16
	if dir != "" {
		dir16, _ = windows.UTF16PtrFromString(dir)
	}

	si := &windows.StartupInfoEx{
		StartupInfo:             windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfoEx{}))},
		ProcThreadAttributeList: attrList.List(),
	}
	pi := new(windows.ProcessInformation)
	flags := uint32(windows.EXTENDED_STARTUPINFO_PRESENT | windows.CREATE_UNICODE_ENVIRONMENT)
	if err := windows.CreateProcess(app16, cmdLine16, nil, nil, false, flags, nil, dir16, &si.StartupInfo, pi); err != nil {
		windows.ClosePseudoConsole(hpc)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		return nil, err
	}

	p := &windowsConPTY{
		hpc:       hpc,
		inWrite:   os.NewFile(uintptr(inWrite), "conpty-in"),
		outRead:   os.NewFile(uintptr(outRead), "conpty-out"),
		proc:      pi.Process,
		thread:    pi.Thread,
		pid:       int(pi.ProcessId),
		shellName: filepath.Base(shellPath),
		done:      make(chan struct{}),
		exitCode:  -1,
	}
	go func() {
		_, _ = windows.WaitForSingleObject(pi.Process, windows.INFINITE)
		var code uint32
		if windows.GetExitCodeProcess(pi.Process, &code) == nil {
			p.exitCode = int(code)
		}
		windows.ClosePseudoConsole(hpc)
		close(p.done)
	}()
	return p, nil
}

func (p *windowsConPTY) Read(buf []byte) (int, error)  { return p.outRead.Read(buf) }
func (p *windowsConPTY) Write(buf []byte) (int, error) { return p.inWrite.Write(buf) }
func (p *windowsConPTY) ShellName() string             { return p.shellName }
func (p *windowsConPTY) PID() int                      { return p.pid }

func (p *windowsConPTY) Resize(cols, rows int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return os.ErrClosed
	}
	cols, rows = clampTerminalSize(cols, rows)
	return windows.ResizePseudoConsole(p.hpc, windows.Coord{X: int16(cols), Y: int16(rows)})
}

func (p *windowsConPTY) Wait() int {
	<-p.done
	return p.exitCode
}

func (p *windowsConPTY) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.mu.Unlock()

	_ = windows.TerminateProcess(p.proc, 1)
	windows.ClosePseudoConsole(p.hpc)
	_ = p.inWrite.Close()
	_ = p.outRead.Close()
	<-p.done
	_ = windows.CloseHandle(p.thread)
	_ = windows.CloseHandle(p.proc)
	return nil
}
