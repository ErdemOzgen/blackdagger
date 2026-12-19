package management

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/gottyview"
)

type terminalResponse struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
}

func (terminalResponse) SetWriteDeadline(time.Time) error { return nil }
func (w terminalResponse) Flush()                         { w.ResponseRecorder.Flush(); w.cancel() }

func TestSystemTerminalVisibility(t *testing.T) {
	a, k := testApp(t)
	a.Password = "test"
	request := func(session, pass, route string) *httptest.ResponseRecorder {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		r := httptest.NewRequestWithContext(ctx, "GET", "http://"+a.Host+a.Base+"api/v2/"+route, nil)
		r.Header.Set("Accept", "text/event-stream")
		r.SetBasicAuth("operator", pass)
		r.AddCookie(&http.Cookie{Name: "bd", Value: session})
		w := terminalResponse{httptest.NewRecorder(), cancel}
		a.ServeHTTP(w, r)
		return w.ResponseRecorder
	}
	const route = "system-terminal"
	must(t, request(k, "test", route).Code == 404)
	a.SystemTerminal = true
	good := request(k, "test", route)
	must(t, good.Code == 200 && strings.HasPrefix(good.Body.String(), "data: 1") && good.Header().Get("Cache-Control") == "no-store")
	must(t, strings.Contains(request(k, "test", "health").Body.String(), `"systemTerminal":true`))
	must(t, request(k, "wrong", route).Code == 401)
	must(t, request(k, "test", route+"?url=other").Code != 200)
	for _, role := range []string{"viewer", "mcp", "extension", "anonymous"} {
		id := a.session(role)
		must(t, request(id, "test", route).Code == 404)
		must(t, !strings.Contains(request(id, "test", "health").Body.String(), "systemTerminal"))
	}
	must(t, call(a, "ext:"+a.session("extension"), route, "").Code == 404)
	a.Sessions[k].Until = time.Now().Add(-time.Hour)
	must(t, request(k, "test", route).Code == 404)
	a.Password = ""
	must(t, request(a.session("maintainer"), "", route).Code == 404)
	b, err := os.ReadFile(filepath.Join(a.Dir, "audit.jsonl"))
	must(t, err == nil && strings.Contains(string(b), route) && !strings.Contains(string(b), k))
}

func TestSystemTerminalScopeAndRevocation(t *testing.T) {
	a, k := testApp(t)
	a.Password = "test"
	a.SystemTerminal = true
	a.Live = nil
	grant := a.Sessions[k]
	guard := a.terminalGuard(k, grant)
	ws, err := load(a.Dir)
	must(t, err == nil)
	ws.Workflows = []Workflow{
		{ID: "first", Project: grant.Project, Revision: 1, History: []Record{{ID: "run1", At: time.Now(), State: "running"}}},
		{ID: "second", Project: "Other", Revision: 1},
	}
	must(t, save(a.Dir, ws) == nil)
	var calls int
	emit := func(c *gottyview.Counts) error {
		calls++
		must(t, c.Total == 1 && c.Unknown == 1 && c.Failed == 0)
		return nil
	}
	must(t, guard(emit) == nil)
	grant.Role = "viewer"
	must(t, guard(emit) != nil)
	grant.Role = "maintainer"
	grant.Project = "Other"
	must(t, guard(emit) != nil)
	grant.Project = "Alpha"
	delete(a.Sessions, k)
	must(t, guard(emit) != nil && calls == 1)
}

func TestAdminRoleSeparationAndSessions(t *testing.T) {
	a, _ := testApp(t)
	now := time.Now().UTC()
	a.now = func() time.Time { return now }
	a.Password = "operator-secret-password-0123456789"
	a.AdminUser = "admin"
	a.AdminPassword = "admin-dedicated-password-0123456789"
	a.SystemTerminal = true

	login := func(user, pass string) (int, string) {
		r := httptest.NewRequest("GET", "http://"+a.Host+a.Base, nil)
		r.SetBasicAuth(user, pass)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		var cookie string
		for _, c := range w.Result().Cookies() {
			if c.Name == "bd" {
				cookie = c.Value
			}
		}
		return w.Code, cookie
	}
	req := func(user, pass, cookie, route, body string, sse bool) *httptest.ResponseRecorder {
		method := "GET"
		if body != "" {
			method = "POST"
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		r := httptest.NewRequestWithContext(ctx, method, "http://"+a.Host+a.Base+"api/v2/"+route, strings.NewReader(body))
		r.Header.Set("Origin", "http://"+a.Host)
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if sse {
			r.Header.Set("Accept", "text/event-stream")
		}
		if user != "" {
			r.SetBasicAuth(user, pass)
		}
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: "bd", Value: cookie})
		}
		w := terminalResponse{httptest.NewRecorder(), cancel}
		a.ServeHTTP(w, r)
		return w.ResponseRecorder
	}

	// Admin username cannot use operator password (role confusion blocked).
	code, _ := login("admin", a.Password)
	must(t, code == 401)

	// Operator gets maintainer session without admin or system-terminal rights.
	code, opCookie := login("operator", a.Password)
	must(t, code == 200 && opCookie != "")
	opHealth := req("operator", a.Password, opCookie, "health", "", false)
	must(t, opHealth.Code == 200 && !strings.Contains(opHealth.Body.String(), `"systemTerminal":true`) && strings.Contains(opHealth.Body.String(), `"canAdmin":false`))
	must(t, req("operator", a.Password, opCookie, "system-terminal", "", true).Code == 404)
	must(t, req("operator", a.Password, opCookie, "admin/sessions", "", false).Code == 404)
	must(t, req("operator", a.Password, opCookie, "admin/audit", "", false).Code == 404)
	must(t, req("operator", a.Password, opCookie, "admin/sessions/revoke", `{"op":"revoke-others"}`, false).Code == 404)

	// Admin gets dedicated admin session.
	code, adminCookie := login("admin", a.AdminPassword)
	must(t, code == 200 && adminCookie != "")

	// Cross-role cookie isolation: maintainer cookie rejected under admin BasicAuth and vice versa.
	must(t, req("admin", a.AdminPassword, opCookie, "admin/sessions", "", false).Code == 404)
	must(t, req("operator", a.Password, adminCookie, "admin/sessions", "", false).Code == 404)

	adminHealth := req("admin", a.AdminPassword, adminCookie, "health", "", false)
	must(t, adminHealth.Code == 200 && strings.Contains(adminHealth.Body.String(), `"systemTerminal":true`) && strings.Contains(adminHealth.Body.String(), `"canAdmin":true`) && strings.Contains(adminHealth.Body.String(), `"adminSeparated":true`))
	st := req("admin", a.AdminPassword, adminCookie, "system-terminal", "", true)
	must(t, st.Code == 200 && strings.HasPrefix(st.Body.String(), "data: 1"))

	// Sessions list returns opaque handles, never raw cookie values or secrets.
	sessResp := req("admin", a.AdminPassword, adminCookie, "admin/sessions", "", false)
	must(t, sessResp.Code == 200 && !strings.Contains(sessResp.Body.String(), adminCookie) && !strings.Contains(sessResp.Body.String(), opCookie) && !strings.Contains(sessResp.Body.String(), a.AdminPassword))

	// Revoke operator session by opaque handle.
	opHandle := a.Sessions[opCookie].ID
	must(t, opHandle != "" && opHandle != opCookie)
	must(t, req("admin", a.AdminPassword, adminCookie, "admin/sessions/revoke", `{"sessionId":"`+opHandle+`"}`, false).Code == 200)
	must(t, req("operator", a.Password, opCookie, "workflows", "", false).Code == 404)

	// Audit log contains entries without raw cookies or passwords.
	auditResp := req("admin", a.AdminPassword, adminCookie, "admin/audit?limit=20", "", false)
	must(t, auditResp.Code == 200 && strings.Contains(auditResp.Body.String(), `"admin.sessions"`) && !strings.Contains(auditResp.Body.String(), a.AdminPassword) && !strings.Contains(auditResp.Body.String(), adminCookie))

	// Idle expiration after 5 minutes terminates admin session and terminal guard.
	guard := a.terminalGuard(adminCookie, a.Sessions[adminCookie])
	now = now.Add(5 * time.Minute)
	must(t, guard(func(*gottyview.Counts) error { return nil }) != nil)
	must(t, req("admin", a.AdminPassword, adminCookie, "admin/sessions", "", false).Code == 404)

	// Absolute max lifetime (30 minutes) expires even with periodic activity.
	code, adminCookie2 := login("admin", a.AdminPassword)
	must(t, code == 200)
	for range 7 {
		now = now.Add(4 * time.Minute)
		must(t, req("admin", a.AdminPassword, adminCookie2, "health", "", false).Code == 200)
	}
	now = now.Add(3 * time.Minute) // 31 minutes total
	must(t, req("admin", a.AdminPassword, adminCookie2, "admin/sessions", "", false).Code == 404)

	// Self-revocation immediately ends session and terminal access.
	code, adminCookie3 := login("admin", a.AdminPassword)
	must(t, code == 200)
	must(t, req("admin", a.AdminPassword, adminCookie3, "admin/sessions/revoke", `{"op":"revoke-self"}`, false).Code == 200)
	must(t, req("admin", a.AdminPassword, adminCookie3, "system-terminal", "", true).Code == 404)

	// Non-admin roles (viewer, extension, mcp) never access admin routes.
	must(t, call(a, "ext:"+a.session("extension"), "admin/sessions", "").Code == 404)
	must(t, call(a, "ext:"+a.session("extension"), "admin/audit", "").Code == 404)
	must(t, call(a, "ext:"+a.session("extension"), "admin/sessions/revoke", `{"op":"revoke-others"}`).Code == 404)
	for _, role := range []string{"viewer", "mcp"} {
		sk := a.session(role)
		// Without BasicAuth returns 401; even with operator BasicAuth returns 404.
		must(t, call(a, sk, "admin/sessions", "").Code == 401)
		must(t, req("operator", a.Password, sk, "admin/sessions", "", false).Code == 404)
		must(t, req("operator", a.Password, sk, "admin/audit", "", false).Code == 404)
		must(t, req("operator", a.Password, sk, "admin/sessions/revoke", `{"op":"revoke-others"}`, false).Code == 404)
	}
}
