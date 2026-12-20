//go:build darwin || linux

package management

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.uber.org/goleak"
	"golang.org/x/net/websocket"
)

func TestHostShellAuthIsolationInteractiveAndCleanup(t *testing.T) {
	defer goleak.VerifyNone(t, goleak.IgnoreCurrent())

	dir := t.TempDir()
	_, err := Open(dir)
	must(t, err == nil)

	srv := httptest.NewServer(nil)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)

	app := New(dir, u.Host, "/local/")
	app.Password = "operator-secret-value-at-least-32-chars-01"
	app.AdminUser = "admin"
	app.AdminPassword = "admin-secret-value-at-least-32-chars-00002"
	app.MCPKey = "mcp-secret-key-value-at-least-32-chars-003"
	app.SystemTerminal = true
	app.HostShell = false
	srv.Config.Handler = app
	defer app.CloseShells()

	base := srv.URL + "/local/"
	origin := "http://" + u.Host

	post := func(route, body, user, pass, cookie, orig string) *http.Response {
		req, err := http.NewRequest("POST", base+"api/v2/"+route, strings.NewReader(body))
		must(t, err == nil)
		req.Header.Set("Content-Type", "application/json")
		if orig != "" {
			req.Header.Set("Origin", orig)
		}
		if user != "" {
			req.SetBasicAuth(user, pass)
		}
		if cookie != "" {
			req.Header.Set("Cookie", "bd="+cookie)
		}
		res, err := http.DefaultClient.Do(req)
		must(t, err == nil)
		return res
	}
	get := func(route, user, pass, cookie string) *http.Response {
		req, err := http.NewRequest("GET", base+"api/v2/"+route, nil)
		must(t, err == nil)
		if user != "" {
			req.SetBasicAuth(user, pass)
		}
		if cookie != "" {
			req.Header.Set("Cookie", "bd="+cookie)
		}
		res, err := http.DefaultClient.Do(req)
		must(t, err == nil)
		return res
	}
	login := func(user, pass string) string {
		req, err := http.NewRequest("GET", base, nil)
		must(t, err == nil)
		req.SetBasicAuth(user, pass)
		res, err := http.DefaultClient.Do(req)
		must(t, err == nil)
		defer res.Body.Close()
		must(t, res.StatusCode == 200)
		for _, c := range res.Cookies() {
			if c.Name == "bd" {
				return c.Value
			}
		}
		t.Fatal("missing session cookie")
		return ""
	}

	adminCookie := login("admin", app.AdminPassword)
	opCookie := login("operator", app.Password)

	// 1. Disabled by default -> ticket returns 404.
	res := post("admin/shell/ticket", "{}", "admin", app.AdminPassword, adminCookie, origin)
	res.Body.Close()
	must(t, res.StatusCode == 404)

	// Enable HostShell via live config API as admin.
	res = post("config", `{"hostShell":true}`, "admin", app.AdminPassword, adminCookie, origin)
	must(t, res.StatusCode == 200)
	res.Body.Close()
	must(t, app.HostShell)

	// 2. Role isolation: operator, foreign origin, and MCP bearer are strictly denied.
	res = post("admin/shell/ticket", "{}", "operator", app.Password, opCookie, origin)
	res.Body.Close()
	must(t, res.StatusCode == 404)

	res = post("admin/shell/ticket", "{}", "admin", app.AdminPassword, adminCookie, "http://evil.example")
	res.Body.Close()
	must(t, res.StatusCode == 403)

	mcpReq, _ := http.NewRequest("POST", base+"api/v2/admin/shell/ticket", strings.NewReader("{}"))
	mcpReq.Header.Set("Content-Type", "application/json")
	mcpReq.Header.Set("Origin", origin)
	mcpReq.Header.Set("Authorization", "Bearer "+app.MCPKey)
	mcpRes, err := http.DefaultClient.Do(mcpReq)
	must(t, err == nil)
	mcpRes.Body.Close()
	must(t, mcpRes.StatusCode != 200)

	// Operator health must NOT report hostShell:true.
	opHealth := get("health", "operator", app.Password, opCookie)
	var opBody map[string]any
	must(t, json.NewDecoder(opHealth.Body).Decode(&opBody) == nil)
	opHealth.Body.Close()
	must(t, opBody["hostShell"] == nil || opBody["hostShell"] == false)

	// Admin health reports hostShell:true.
	adHealth := get("health", "admin", app.AdminPassword, adminCookie)
	var adBody map[string]any
	must(t, json.NewDecoder(adHealth.Body).Decode(&adBody) == nil)
	adHealth.Body.Close()
	must(t, adBody["hostShell"] == true)

	// 3. Mint single-use ticket and connect real WebSocket PTY!
	res = post("admin/shell/ticket", "{}", "admin", app.AdminPassword, adminCookie, origin)
	must(t, res.StatusCode == 200)
	var ticketResp struct {
		Ticket string `json:"ticket"`
	}
	must(t, json.NewDecoder(res.Body).Decode(&ticketResp) == nil)
	res.Body.Close()
	must(t, len(ticketResp.Ticket) >= 32)

	wsURL := "ws://" + u.Host + "/local/api/v2/admin/shell/ws?ticket=" + url.QueryEscape(ticketResp.Ticket) + "&cols=90&rows=25"
	cfg, err := websocket.NewConfig(wsURL, origin)
	must(t, err == nil)
	cfg.Header.Set("Cookie", "bd="+adminCookie)
	basic := base64.StdEncoding.EncodeToString([]byte("admin:" + app.AdminPassword))
	cfg.Header.Set("Authorization", "Basic "+basic)

	ws, err := websocket.DialConfig(cfg)
	must(t, err == nil)
	defer ws.Close()

	// Expect ready frame.
	var ready map[string]any
	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	must(t, websocket.JSON.Receive(ws, &ready) == nil)
	must(t, ready["type"] == "ready")
	shellID, _ := ready["id"].(string)
	must(t, strings.HasPrefix(shellID, "SH-"))

	// Single-use ticket cannot be reused!
	_, reuseErr := websocket.DialConfig(cfg)
	must(t, reuseErr != nil)

	// Send real interactive command and read PTY stdout.
	marker := "BD_PTY_VERIFY_4207"
	cmdB64 := base64.StdEncoding.EncodeToString([]byte("echo " + marker + "\r"))
	must(t, websocket.JSON.Send(ws, object{"type": "input", "encoding": "base64", "data": cmdB64}) == nil)

	var combined bytes.Buffer
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
		var msg map[string]any
		if err := websocket.JSON.Receive(ws, &msg); err != nil {
			break
		}
		if msg["type"] == "output" {
			if rawB64, ok := msg["data"].(string); ok {
				if decoded, derr := base64.StdEncoding.DecodeString(rawB64); derr == nil {
					combined.Write(decoded)
					if strings.Contains(combined.String(), marker) {
						break
					}
				}
			}
		}
	}
	must(t, strings.Contains(combined.String(), marker))

	// Resize PTY and verify admin/sessions reports the active shell and updated size.
	must(t, websocket.JSON.Send(ws, object{"type": "resize", "cols": 115, "rows": 35}) == nil)
	time.Sleep(100 * time.Millisecond)

	sessRes := get("admin/sessions", "admin", app.AdminPassword, adminCookie)
	must(t, sessRes.StatusCode == 200)
	var sessPayload struct {
		HostShellEnabled bool        `json:"hostShellEnabled"`
		Shells           []shellView `json:"shells"`
	}
	must(t, json.NewDecoder(sessRes.Body).Decode(&sessPayload) == nil)
	sessRes.Body.Close()
	must(t, sessPayload.HostShellEnabled)
	must(t, len(sessPayload.Shells) == 1)
	must(t, sessPayload.Shells[0].ID == shellID)
	must(t, sessPayload.Shells[0].Cols == 115 && sessPayload.Shells[0].Rows == 35)

	// 4. Remote admin terminate kills shell immediately and cleanly.
	termRes := post("admin/shells/terminate", `{"shellId":"`+shellID+`"}`, "admin", app.AdminPassword, adminCookie, origin)
	must(t, termRes.StatusCode == 200)
	termRes.Body.Close()

	// Wait briefly for server cleanup & EOF.
	_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		var msg map[string]any
		if err := websocket.JSON.Receive(ws, &msg); err != nil {
			break
		}
		if msg["type"] == "exit" {
			break
		}
	}
	_ = ws.Close()

	// Wait up to 2s for active shells map to drop to 0.
	waitClean := time.Now().Add(2 * time.Second)
	for time.Now().Before(waitClean) {
		app.mu.Lock()
		n := len(app.shells)
		app.mu.Unlock()
		if n == 0 {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	app.mu.Lock()
	must(t, len(app.shells) == 0)
	app.mu.Unlock()

	// 5. Verify audit trail recorded shell lifecycle and never logged command text.
	auditBytes, err := os.ReadFile(filepath.Join(dir, "audit.jsonl"))
	must(t, err == nil)
	auditText := string(auditBytes)
	must(t, strings.Contains(auditText, `"host-shell-open"`))
	must(t, strings.Contains(auditText, `"host-shell-terminate"`))
	must(t, strings.Contains(auditText, `"host-shell-close"`))
	must(t, !strings.Contains(auditText, marker))

	// 6. Container mode strictly forces hostShell off.
	app.Container = true
	must(t, !app.hostShellEnabled())
	res = post("config", `{"hostShell":true}`, "admin", app.AdminPassword, adminCookie, origin)
	must(t, res.StatusCode == 200)
	res.Body.Close()
	must(t, !app.hostShellEnabled())
}
