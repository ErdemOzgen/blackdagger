package management

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"runtime"
	"sort"
	"sync"
	"time"

	"golang.org/x/net/websocket"
)

const (
	maxHostShells      = 4
	maxShellTickets    = 16
	shellTicketTTL     = 30 * time.Second
	maxShellInputBytes = 16 * 1024
)

type hostPTY interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Resize(cols, rows int) error
	Close() error
	Wait() int
	ShellName() string
	PID() int
}

type shellTicket struct {
	token         string
	sessionKey    string
	sessionHandle string
	subject       string
	role          string
	expires       time.Time
}

type activeShell struct {
	id            string
	sessionKey    string
	sessionHandle string
	subject       string
	shellName     string
	cols          int
	rows          int
	started       time.Time
	pty           hostPTY
	closeOnce     sync.Once
	terminate     func(reason string)
}

type shellView struct {
	ID            string `json:"id"`
	SessionID     string `json:"sessionId"`
	Subject       string `json:"subject"`
	Shell         string `json:"shell"`
	Cols          int    `json:"cols"`
	Rows          int    `json:"rows"`
	StartedAt     string `json:"startedAt"`
}

func clampTerminalSize(cols, rows int) (int, int) {
	if cols <= 0 {
		cols = 100
	}
	if rows <= 0 {
		rows = 30
	}
	if cols < 20 {
		cols = 20
	}
	if cols > 300 {
		cols = 300
	}
	if rows < 5 {
		rows = 5
	}
	if rows > 120 {
		rows = 120
	}
	return cols, rows
}

func (a *App) hostShellEnabled() bool {
	return a.HostShell && !a.Container && a.hasBrowserAuth()
}

func (a *App) pruneShellTickets(now time.Time) {
	for k, t := range a.shellTickets {
		if t == nil || !now.Before(t.expires) {
			delete(a.shellTickets, k)
		}
	}
}

func (a *App) issueShellTicket(sessionKey string, grant *Session, now time.Time) (string, error) {
	if !a.hostShellEnabled() || grant == nil || !a.sessionAllows(grant, "host-shell", now) {
		return "", errors.New("FORBIDDEN")
	}
	if a.shellTickets == nil {
		a.shellTickets = map[string]*shellTicket{}
	}
	a.pruneShellTickets(now)
	if len(a.shellTickets) >= maxShellTickets {
		// Evict oldest ticket to avoid unbounded map growth.
		var oldestKey string
		var oldest time.Time
		for k, t := range a.shellTickets {
			if oldestKey == "" || t.expires.Before(oldest) {
				oldestKey = k
				oldest = t.expires
			}
		}
		if oldestKey != "" {
			delete(a.shellTickets, oldestKey)
		}
	}
	tok, err := randomHexKey()
	if err != nil {
		tok = id() + id()
	}
	sub := grant.Subject
	if sub == "" {
		sub = grant.Role
	}
	a.shellTickets[tok] = &shellTicket{
		token:         tok,
		sessionKey:    sessionKey,
		sessionHandle: grant.ID,
		subject:       sub,
		role:          grant.Role,
		expires:       now.Add(shellTicketTTL),
	}
	return tok, nil
}

func (a *App) consumeShellTicket(token, sessionKey string, grant *Session, now time.Time) bool {
	if token == "" || grant == nil || a.shellTickets == nil {
		return false
	}
	a.pruneShellTickets(now)
	for k, t := range a.shellTickets {
		if subtle.ConstantTimeCompare([]byte(token), []byte(t.token)) == 1 {
			delete(a.shellTickets, k)
			return now.Before(t.expires) &&
				subtle.ConstantTimeCompare([]byte(t.sessionKey), []byte(sessionKey)) == 1 &&
				t.role == grant.Role
		}
	}
	return false
}

func (a *App) listShells() []shellView {
	rows := make([]shellView, 0, len(a.shells))
	for _, sh := range a.shells {
		if sh == nil {
			continue
		}
		rows = append(rows, shellView{
			ID:        sh.id,
			SessionID: sh.sessionHandle,
			Subject:   sh.subject,
			Shell:     sh.shellName,
			Cols:      sh.cols,
			Rows:      sh.rows,
			StartedAt: sh.started.UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].StartedAt > rows[j].StartedAt })
	return rows
}

func (a *App) killShellLocked(shellID, reason string) int {
	if shellID == "" {
		return 0
	}
	sh := a.shells[shellID]
	if sh == nil {
		return 0
	}
	if sh.terminate != nil {
		go sh.terminate(reason)
	}
	return 1
}

func (a *App) killSessionShellsLocked(sessionKey, reason string) int {
	n := 0
	for _, sh := range a.shells {
		if sh != nil && sh.sessionKey == sessionKey {
			if sh.terminate != nil {
				go sh.terminate(reason)
			}
			n++
		}
	}
	return n
}

func (a *App) killAllShellsLocked(reason string) int {
	n := 0
	for _, sh := range a.shells {
		if sh != nil && sh.terminate != nil {
			go sh.terminate(reason)
			n++
		}
	}
	return n
}

// CloseShells terminates all active interactive host shells cleanly.
// Safe to call during graceful server shutdown.
func (a *App) CloseShells() {
	a.mu.Lock()
	shells := make([]*activeShell, 0, len(a.shells))
	for _, sh := range a.shells {
		if sh != nil {
			shells = append(shells, sh)
		}
	}
	a.mu.Unlock()
	for _, sh := range shells {
		if sh.terminate != nil {
			sh.terminate("server shutting down")
		}
	}
}

type shellClientMsg struct {
	Type     string `json:"type"`
	Data     string `json:"data,omitempty"`
	Encoding string `json:"encoding,omitempty"`
	Cols     int    `json:"cols,omitempty"`
	Rows     int    `json:"rows,omitempty"`
}

// serveShellWS expects a.mu to be HELD on entry and re-acquires a.mu before return.
func (a *App) serveShellWS(w http.ResponseWriter, r *http.Request, sessionKey string, grant *Session, cols, rows int) {
	origin := r.Header.Get("Origin")
	if origin != "http://"+a.Host {
		_ = a.audit(grant, "host-shell-open", false)
		fail(w, 403, "Forbidden")
		return
	}
	now := a.now()
	if !a.hostShellEnabled() || !a.sessionAllows(grant, "host-shell", now) {
		_ = a.audit(grant, "host-shell-open", false)
		fail(w, 404, "Unavailable")
		return
	}
	ticket := r.URL.Query().Get("ticket")
	if !a.consumeShellTicket(ticket, sessionKey, grant, now) {
		_ = a.audit(grant, "host-shell-open", false)
		fail(w, 401, "Unauthorized")
		return
	}
	if a.shells == nil {
		a.shells = map[string]*activeShell{}
	}
	if len(a.shells) >= maxHostShells {
		_ = a.audit(grant, "host-shell-open", false)
		fail(w, 429, "TOO_MANY_SHELLS")
		return
	}
	cols, rows = clampTerminalSize(cols, rows)
	shID := "SH-" + id()[:8]
	sub := grant.Subject
	if sub == "" {
		sub = grant.Role
	}
	// Reserve slot before releasing a.mu so concurrent handshakes cannot exceed maxHostShells.
	placeholder := &activeShell{
		id:            shID,
		sessionKey:    sessionKey,
		sessionHandle: grant.ID,
		subject:       sub,
		cols:          cols,
		rows:          rows,
		started:       now,
	}
	a.shells[shID] = placeholder

	a.mu.Unlock()
	defer a.mu.Lock()

	wsServer := websocket.Server{
		Handshake: func(cfg *websocket.Config, req *http.Request) error {
			// Origin, auth, role, and single-use ticket are already strictly verified above.
			return nil
		},
		Handler: func(ws *websocket.Conn) {
			// Clear http.Server's short ReadTimeout/WriteTimeout on the hijacked conn;
			// the session watchdog below enforces admin idle & absolute deadlines.
			_ = ws.SetDeadline(time.Time{})
			a.runShellSession(ws, placeholder, sessionKey, grant)
		},
	}
	wsServer.ServeHTTP(w, r)

	// Ensure slot is cleaned up even if WebSocket upgrade failed before Handler ran.
	a.mu.Lock()
	if cur, ok := a.shells[shID]; ok && cur == placeholder && cur.pty == nil {
		delete(a.shells, shID)
	}
	a.mu.Unlock()
}

func (a *App) runShellSession(ws *websocket.Conn, slot *activeShell, sessionKey string, grant *Session) {
	var writeMu sync.Mutex
	sendJSON := func(v object) {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = websocket.JSON.Send(ws, v)
	}

	pty, err := startHostPTY(a.Dir, slot.cols, slot.rows)
	if err != nil {
		a.mu.Lock()
		delete(a.shells, slot.id)
		_ = a.audit(grant, "host-shell-open", false)
		a.mu.Unlock()
		sendJSON(object{"type": "error", "message": "Interactive host shell unavailable on this host (" + err.Error() + ")"})
		_ = ws.Close()
		return
	}

	stopCh := make(chan struct{})
	terminate := func(reason string) {
		slot.closeOnce.Do(func() {
			if reason != "" {
				sendJSON(object{"type": "exit", "code": -1, "reason": reason})
			}
			close(stopCh)
			_ = pty.Close()
			_ = ws.Close()
		})
	}

	a.mu.Lock()
	if !a.hostShellEnabled() || a.Sessions[sessionKey] != grant {
		delete(a.shells, slot.id)
		_ = a.audit(grant, "host-shell-open", false)
		a.mu.Unlock()
		_ = pty.Close()
		sendJSON(object{"type": "exit", "code": -1, "reason": "session expired or revoked"})
		_ = ws.Close()
		return
	}
	slot.pty = pty
	slot.shellName = pty.ShellName()
	slot.terminate = terminate
	_ = a.audit(grant, "host-shell-open", true)
	a.mu.Unlock()

	defer func() {
		terminate("")
		a.mu.Lock()
		delete(a.shells, slot.id)
		_ = a.audit(grant, "host-shell-close", true)
		a.mu.Unlock()
	}()

	sendJSON(object{
		"type":     "ready",
		"id":       slot.id,
		"shell":    pty.ShellName(),
		"platform": runtime.GOOS + "/" + runtime.GOARCH,
		"cols":     slot.cols,
		"rows":     slot.rows,
	})

	var wg sync.WaitGroup
	// 1. PTY stdout -> WebSocket
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 4096)
		for {
			n, rerr := pty.Read(buf)
			if n > 0 {
				sendJSON(object{
					"type": "output",
					"data": base64.StdEncoding.EncodeToString(buf[:n]),
				})
			}
			if rerr != nil {
				code := pty.Wait()
				slot.closeOnce.Do(func() {
					sendJSON(object{"type": "exit", "code": code, "reason": "exited"})
					close(stopCh)
					_ = ws.Close()
				})
				return
			}
		}
	}()

	// 2. Watchdog: enforce admin session validity, idle/absolute TTLs, and live HostShell toggle.
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				a.mu.Lock()
				now := a.now()
				valid := a.hostShellEnabled() &&
					a.Sessions[sessionKey] == grant &&
					a.sessionAllows(grant, "host-shell", now)
				a.mu.Unlock()
				if !valid {
					terminate("session expired or revoked")
					return
				}
			}
		}
	}()

	// 3. WebSocket -> PTY stdin / resize
	for {
		var raw string
		if err := websocket.Message.Receive(ws, &raw); err != nil {
			if !errors.Is(err, io.EOF) {
				terminate("")
			}
			break
		}
		if len(raw) > maxShellInputBytes*2 {
			continue
		}
		var msg shellClientMsg
		if json.Unmarshal([]byte(raw), &msg) != nil {
			continue
		}
		switch msg.Type {
		case "input":
			var data []byte
			if msg.Encoding == "base64" {
				decoded, derr := base64.StdEncoding.DecodeString(msg.Data)
				if derr != nil || len(decoded) > maxShellInputBytes {
					continue
				}
				data = decoded
			} else {
				if len(msg.Data) > maxShellInputBytes {
					continue
				}
				data = []byte(msg.Data)
			}
			if len(data) == 0 {
				continue
			}
			a.mu.Lock()
			now := a.now()
			valid := a.hostShellEnabled() &&
				a.Sessions[sessionKey] == grant &&
				a.sessionAllows(grant, "host-shell", now)
			if valid {
				grant.LastActive = now
			}
			a.mu.Unlock()
			if !valid {
				terminate("session expired or revoked")
				break
			}
			if _, werr := pty.Write(data); werr != nil {
				terminate("")
				break
			}
		case "resize":
			c, r := clampTerminalSize(msg.Cols, msg.Rows)
			if pty.Resize(c, r) == nil {
				a.mu.Lock()
				slot.cols = c
				slot.rows = r
				a.mu.Unlock()
			}
		case "ping":
			sendJSON(object{"type": "pong"})
		}
	}
	terminate("")
	wg.Wait()
}
