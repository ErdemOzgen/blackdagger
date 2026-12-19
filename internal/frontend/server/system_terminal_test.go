package server

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type terminalResponse struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
}

func (terminalResponse) SetWriteDeadline(time.Time) error { return nil }
func (w terminalResponse) Flush()                         { w.ResponseRecorder.Flush(); w.cancel() }

func TestSystemTerminalRequiresBrowserLogin(t *testing.T) {
	s := &Server{basicAuth: &BasicAuth{Username: "operator", Password: "test"}, systemTerminal: true, started: time.Now()}
	for _, tc := range []struct {
		auth, method, path string
		want               int
	}{
		{"", "GET", "/system-terminal", 401},
		{"Bearer dummy", "GET", "/system-terminal", 401},
		{"wrong", "GET", "/system-terminal", 401},
		{"correct", "GET", "/system-terminal", 200},
		{"correct", "GET", "/system-terminal?url=other", 404},
		{"correct", "POST", "/system-terminal", 404},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("Accept", "text/event-stream")
		if tc.auth == "correct" {
			r.SetBasicAuth("operator", "test")
		} else if tc.auth == "wrong" {
			r.SetBasicAuth("operator", "other")
		} else {
			r.Header.Set("Authorization", tc.auth)
		}
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		w := terminalResponse{httptest.NewRecorder(), cancel}
		s.handleSystemTerminal(w, r.WithContext(ctx))
		cancel()
		if w.Code != tc.want || (w.Code == 200) != strings.HasPrefix(w.Body.String(), "data: 1") || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s: got %d", tc.auth, tc.method, w.Code)
		}
	}
	s.basicAuth = nil
	w := httptest.NewRecorder()
	s.handleSystemTerminal(w, httptest.NewRequest("GET", "/system-terminal", nil))
	if w.Code != 404 {
		t.Fatal("disabled browser authentication")
	}
}

func TestSystemTerminalDedicatedAdminRoleAndAudit(t *testing.T) {
	dir := t.TempDir()
	s := &Server{
		basicAuth:      &BasicAuth{Username: "operator", Password: "operator-secret-password"},
		adminAuth:      &BasicAuth{Username: "sysadmin", Password: "admin-dedicated-password"},
		adminLogsDir:   dir,
		systemTerminal: true,
		started:        time.Now(),
	}
	send := func(user, pass string) int {
		r := httptest.NewRequest("GET", "/system-terminal", nil)
		r.Header.Set("Accept", "text/event-stream")
		if user != "" {
			r.SetBasicAuth(user, pass)
		}
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		w := terminalResponse{httptest.NewRecorder(), cancel}
		s.handleSystemTerminal(w, r.WithContext(ctx))
		cancel()
		return w.Code
	}
	if code := send("", ""); code != 401 {
		t.Fatalf("missing auth: got %d, want 401", code)
	}
	if code := send("operator", "operator-secret-password"); code != 403 {
		t.Fatalf("operator should be forbidden when dedicated admin configured: got %d, want 403", code)
	}
	if code := send("sysadmin", "wrong"); code != 401 {
		t.Fatalf("wrong admin password: got %d, want 401", code)
	}
	if code := send("sysadmin", "admin-dedicated-password"); code != 200 {
		t.Fatalf("valid admin credentials: got %d, want 200", code)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "system-terminal-audit.jsonl"))
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	text := string(raw)
	if strings.Count(text, "\n") != 4 {
		t.Fatalf("expected 4 audit records, got: %s", text)
	}
	if strings.Contains(text, "admin-dedicated-password") || strings.Contains(text, "operator-secret-password") {
		t.Fatalf("audit log leaked password")
	}
	if !strings.Contains(text, `"admin_role_required"`) || !strings.Contains(text, `"sysadmin"`) {
		t.Fatalf("audit log missing expected role separation metadata: %s", text)
	}
}
