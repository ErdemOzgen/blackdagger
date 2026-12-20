package management

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/gottyview"
)

//go:embed web/* library.json
var assets embed.FS

type object map[string]any
type Session struct {
	ID, Subject, Role, Project string
	Permissions                []string
	CookieAuth                 bool
	Created, LastActive        time.Time
	IdleTimeout                time.Duration
	Until, Opened, Used        time.Time
	Lines                      []string
}

func (s *Session) allows(action string, now time.Time) bool {
	return s.allowsWithPolicy(action, now, false)
}

func (s *Session) allowsWithPolicy(action string, now time.Time, adminSeparated bool) bool {
	if s == nil || !now.Before(s.Until) {
		return false
	}
	if s.IdleTimeout > 0 && !s.LastActive.IsZero() && !now.Before(s.LastActive.Add(s.IdleTimeout)) {
		return false
	}
	if !roleCeiling(s.Role, action, adminSeparated) {
		return false
	}
	if len(s.Permissions) > 0 && !slices.Contains(s.Permissions, action) {
		return false
	}
	if action == "console" {
		return s.Opened.IsZero() || now.Sub(s.Opened) < 30*time.Minute && now.Sub(s.Used) < 5*time.Minute
	}
	return true
}

func (a *App) sessionAllows(s *Session, action string, now time.Time) bool {
	return s.allowsWithPolicy(action, now, a.adminSeparated())
}

type App struct {
	SystemTerminal                           bool
	HostShell, Container                     bool
	AdminUser, AdminPassword                 string
	MCPKey                                   string
	MCPReview                                bool
	MCPEvidence, MCPInventory, MCPDocs       bool
	Mode, ConfigPath                         string
	AutoProvisioned, NoBrowser               bool
	ConfigPort                               int
	bootstrapToken                           string
	bootstrapRole, bootstrapSubject          string
	bootstrapUntil                           time.Time
	shellTickets                             map[string]*shellTicket
	shells                                   map[string]*activeShell
	proposals                                map[string]*proposal
	mu                                       sync.Mutex
	Dir, Host, Password, Base, Project, Role string
	Sessions                                 map[string]*Session
	now                                      func() time.Time
	Live                                     Live
	Pair, PairHandle                         string
	Expires                                  time.Time
	seq                                      int
	Started                                  time.Time
	generation                               int
}

func New(dir, host, base string) *App {
	return &App{Dir: dir, Host: host, Base: base, Project: "Alpha", Role: "maintainer", Sessions: map[string]*Session{}, now: time.Now, Started: time.Now(), Live: localObservation(dir)}
}
func (a *App) session(role string) string {
	return a.newSession(role, role)
}
func (a *App) audit(s *Session, kind string, ok bool) error {
	role, subject, sid := "anonymous", "anonymous", ""
	if s != nil {
		role = s.Role
		if s.Subject != "" {
			subject = s.Subject
		} else {
			subject = s.Role
		}
		sid = s.ID
	}
	f, e := os.OpenFile(filepath.Join(a.Dir, "audit.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	rec := object{"time": a.now().UTC(), "role": role, "subject": subject, "action": kind, "allowed": ok}
	if sid != "" {
		rec["session"] = sid
	}
	return json.NewEncoder(f).Encode(rec)
}
func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, code string) { reply(w, status, object{"error": code}) }
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; form-action 'none'; object-src 'none'; base-uri 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	if r.Host != a.Host || !strings.HasPrefix(r.URL.Path, a.Base) {
		fail(w, 403, "Forbidden")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, a.Base)
	origin := r.Header.Get("Origin")
	ext := strings.HasPrefix(origin, "chrome-extension://")
	if origin != "" && origin != "http://"+a.Host && !ext {
		fail(w, 403, "Forbidden")
		return
	}
	if path == "mcp" {
		a.httpMCP(w, r)
		return
	}
	if path == "api/v2/bootstrap" {
		if ext || r.Method != "GET" {
			fail(w, 403, "Forbidden")
			return
		}
		a.mu.Lock()
		role, sub, ok := a.consumeBootstrap(r.URL.Query().Get("token"), a.now())
		if !ok {
			_ = a.audit(nil, "bootstrap", false)
			a.mu.Unlock()
			fail(w, 401, "Unauthorized")
			return
		}
		a.pruneSessions(a.now())
		sessKey := a.newSession(role, sub)
		a.Sessions[sessKey].CookieAuth = true
		_ = a.audit(a.Sessions[sessKey], "bootstrap", true)
		a.mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "bd", Value: sessKey, HttpOnly: true, Path: a.Base, SameSite: http.SameSiteStrictMode})
		http.Redirect(w, r, a.Base, http.StatusSeeOther)
		return
	}
	auth := r.Header.Get("Authorization")
	bearer := strings.HasPrefix(auth, "Bearer ")
	authRole, authSubject := a.Role, a.Role
	usedCookie := false
	if !bearer && !ext && a.hasBrowserAuth() {
		if auth == "" {
			if cRole, cSub, ok := a.validBrowserCookie(r, a.now()); ok {
				authRole, authSubject, usedCookie = cRole, cSub, true
			}
		}
		if !usedCookie {
			var valid bool
			authRole, authSubject, valid = a.authenticateBasic(r)
			if !valid {
				a.mu.Lock()
				_ = a.audit(nil, "auth.denied", false)
				a.mu.Unlock()
				w.Header().Set("WWW-Authenticate", `Basic realm="Management"`)
				fail(w, 401, "Unauthorized")
				return
			}
		}
	}
	if !strings.HasPrefix(path, "api/v2/") {
		if ext || bearer || r.Method != "GET" || (r.Header.Get("Sec-Fetch-Site") == "cross-site" && r.Header.Get("Sec-Fetch-Mode") != "navigate") {
			fail(w, 403, "Forbidden")
			return
		}
		if path == "gotty-license.txt" {
			gottyview.License(w, r)
			return
		}
		if path == "" && !usedCookie {
			a.mu.Lock()
			a.pruneSessions(a.now())
			http.SetCookie(w, &http.Cookie{Name: "bd", Value: a.newSession(authRole, authSubject), HttpOnly: true, Path: a.Base, SameSite: http.SameSiteStrictMode})
			a.mu.Unlock()
		}
		sub, _ := fs.Sub(assets, "web")
		http.StripPrefix(a.Base, http.FileServer(http.FS(sub))).ServeHTTP(w, r)
		return
	}
	route := strings.TrimPrefix(path, "api/v2/")
	// Paired extensions use a disposable bearer grant. Never allow credentialed CORS.
	if ext {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		if route != "pair" && !bearer {
			fail(w, 403, "Forbidden")
			return
		}
	}
	var input struct {
		YAML, Parent, Op, Code, Text, Step, ReviewID string
		Template, Digest, SessionID, ShellID, Note   string
		PageID, Folder, Title                        string
		Revision                                     int
		Report                                       json.RawMessage
		Instruction, Task                            string
		Budget                                       int
		Port                                         *int     `json:"port"`
		Base                                         string   `json:"base"`
		SystemTerminal                               *bool    `json:"systemTerminal"`
		HostShell                                    *bool    `json:"hostShell"`
		MCPEnabled                                   *bool    `json:"mcpEnabled"`
		MCPReview                                    *bool    `json:"mcpReview"`
		NoBrowser                                    *bool    `json:"noBrowser"`
		MCPScopes                                    []string `json:"mcpScopes"`
	}
	if r.Method == "POST" {
		if (!ext && origin != "http://"+a.Host) || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			fail(w, 403, "Forbidden")
			return
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBytes))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(&struct{}{}) != io.EOF {
			fail(w, 400, "Invalid")
			return
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if route == "pair" && r.Method == "POST" && ext {
		ok := input.Code != "" && now.Before(a.Expires) && subtle.ConstantTimeCompare([]byte(input.Code), []byte(a.Pair)) == 1
		if a.audit(nil, "pair", ok) != nil || !ok {
			fail(w, 403, "Forbidden")
			return
		}
		a.Pair = ""
		reply(w, 200, object{"schema": 2, "token": a.session("extension"), "projectId": a.Project})
		return
	}
	var sessionKey string
	if bearer {
		sessionKey = strings.TrimPrefix(auth, "Bearer ")
	} else if !ext {
		if c, e := r.Cookie("bd"); e == nil {
			sessionKey = c.Value
		}
	}
	s := a.Sessions[sessionKey]
	kind := "denied"
	method := "GET"
	switch route {
	case "workflows", "history", "run", "health", "events":
		kind = "summary"
	case "definition", "inventory", "library", "connections", "inspect", "wiki", "wiki-pages", "wiki-page", "reviews", "system":
		kind = "manage"
	case "config":
		if r.Method == "POST" {
			method = "POST"
			if a.adminSeparated() {
				kind = "admin.sessions"
			} else {
				kind = "manage"
			}
		} else {
			kind = "manage"
		}
	case "output":
		kind = "masked"
	case "reports", "analysis", "sources":
		kind = "evidence"
	case "system-terminal":
		kind = "system-terminal"
	case "admin/shell/ticket":
		method = "POST"
		kind = "host-shell"
	case "admin/shell/ws":
		kind = "host-shell"
	case "admin/shells/terminate":
		method = "POST"
		kind = "admin.sessions"
	case "admin/sessions":
		kind = "admin.sessions"
	case "admin/sessions/revoke":
		method = "POST"
		kind = "admin.sessions"
	case "admin/audit":
		kind = "admin.audit"
	case "console":
		method = "POST"
		kind = "console"
	case "new-review", "wiki-save", "wiki-page-save", "decision", "review", "create", "validate", "save", "start", "code", "revoke", "logout", "import", "analyze", "steer":
		method = "POST"
		kind = "manage"
	}
	q := r.URL.Query()
	project := q.Get("projectId")
	roleMatchesAuth := !a.adminSeparated() || bearer || ext || s == nil || s.Role == authRole
	ok := a.sessionAllows(s, kind, now) && roleMatchesAuth && r.Method == method && (project == "" || project == s.Project) && (!bearer || s.Role == "extension")
	canOpenTerminal := a.SystemTerminal && a.hasBrowserAuth() && !ext && !bearer && roleMatchesAuth && a.sessionAllows(s, "system-terminal", now)
	canHostShell := a.hostShellEnabled() && !ext && !bearer && roleMatchesAuth && a.sessionAllows(s, "host-shell", now)
	canAdmin := a.hasBrowserAuth() && !ext && !bearer && roleMatchesAuth && a.sessionAllows(s, "admin.sessions", now)
	if route == "system-terminal" {
		ok = ok && canOpenTerminal && gottyview.Valid(r)
	}
	if route == "admin/shell/ticket" || route == "admin/shell/ws" {
		ok = ok && canHostShell
	}
	if route == "admin/sessions" || route == "admin/sessions/revoke" || route == "admin/shells/terminate" {
		ok = ok && canAdmin
	}
	if route == "admin/audit" {
		ok = ok && a.hasBrowserAuth() && !ext && !bearer && roleMatchesAuth && a.sessionAllows(s, "admin.audit", now)
	}
	ws, e := load(a.Dir)
	if e != nil {
		fail(w, 503, "Unavailable")
		return
	}
	key := q.Get("workflowId")
	run := q.Get("runId")
	var wf *Workflow
	var selected *Record
	if ok {
		wf = ws.find(s.Project, key)
		if key != "" && wf == nil {
			ok = false
		}
		if wf != nil && run != "" {
			for i := range wf.History {
				if wf.History[i].ID == run {
					selected = &wf.History[i]
				}
			}
		}
		if run != "" && selected == nil {
			ok = false
		}
		switch route {
		case "history", "definition", "save", "start", "wiki", "wiki-save":
			ok = ok && wf != nil
		case "run", "output", "inspect", "decision":
			ok = ok && selected != nil
		case "console":
			switch input.Op {
			case "help", "version", "health", "clear":
			case "status", "summary":
				ok = ok && selected != nil
			default:
				ok = false
			}
		}
	}
	if a.audit(s, kind, ok) != nil {
		fail(w, 503, "Unavailable")
		return
	}
	if !ok {
		fail(w, 404, "Unavailable")
		return
	}
	if route != "events" && route != "system-terminal" && route != "logout" {
		s.LastActive = now
	}
	project = s.Project
	response := object{"schema": 2}
	commit := func() bool {
		if save(a.Dir, ws) != nil {
			fail(w, 500, "Storage")
			return false
		}
		a.seq++
		return true
	}
	switch route {
	case "health":
		response["ready"] = true
		if canOpenTerminal {
			response["systemTerminal"] = true
		}
		if canHostShell {
			response["hostShell"] = true
		}
		response["canManage"] = a.sessionAllows(s, "manage", now)
		response["canAdmin"] = canAdmin
		response["adminSeparated"] = a.adminSeparated()
		response["role"] = s.Role
		if s.Subject != "" {
			response["subject"] = s.Subject
		} else {
			response["subject"] = s.Role
		}
		if len(s.Permissions) > 0 {
			response["permissions"] = s.Permissions
		} else {
			response["permissions"] = permissionsFor(s.Role, a.adminSeparated())
		}
		response["version"] = Version
		response["projectId"] = project
	case "admin/sessions":
		for k, v := range a.adminSessions(&ws, sessionKey, now) {
			response[k] = v
		}
	case "admin/sessions/revoke":
		revoked, ok := a.adminRevoke(sessionKey, input.SessionID, input.Op)
		if !ok {
			fail(w, 409, "Conflict")
			return
		}
		response["revoked"] = revoked
	case "admin/shell/ticket":
		tok, err := a.issueShellTicket(sessionKey, s, now)
		if err != nil {
			fail(w, 403, "Forbidden")
			return
		}
		response["ticket"] = tok
		response["expiresInSec"] = int(shellTicketTTL.Seconds())
		response["platform"] = runtime.GOOS + "/" + runtime.GOARCH
		response["maxSessions"] = maxHostShells
	case "admin/shell/ws":
		cols, _ := strconv.Atoi(q.Get("cols"))
		rows, _ := strconv.Atoi(q.Get("rows"))
		a.serveShellWS(w, r, sessionKey, s, cols, rows)
		return
	case "admin/shells/terminate":
		terminated := 0
		if input.Op == "all" {
			terminated = a.killAllShellsLocked("terminated by admin")
		} else {
			terminated = a.killShellLocked(input.ShellID, "terminated by admin")
		}
		_ = a.audit(s, "host-shell-terminate", terminated > 0)
		response["terminated"] = terminated
	case "admin/audit":
		limit := 50
		if q.Has("limit") {
			n, err := strconv.Atoi(q.Get("limit"))
			if err != nil || n < 1 || n > maxAdminAuditRows {
				fail(w, 400, "LIMIT")
				return
			}
			limit = n
		}
		entries, err := a.adminAudit(limit)
		if err != nil {
			fail(w, 503, "Unavailable")
			return
		}
		response["entries"] = entries
	case "config":
		canEdit := !ext && !bearer && (!a.adminSeparated() || canAdmin) && a.sessionAllows(s, "manage", now)
		if r.Method == "POST" {
			if !canEdit {
				fail(w, 403, "Forbidden")
				return
			}
			if err := a.saveUserConfig(input.Port, input.Base, input.SystemTerminal, input.HostShell, input.MCPEnabled, input.MCPReview, input.NoBrowser, input.MCPScopes); err != nil {
				fail(w, 400, err.Error())
				return
			}
			response["saved"] = true
			response["restartRequired"] = input.Port != nil || input.Base != "" || input.SystemTerminal != nil || input.MCPEnabled != nil || input.MCPReview != nil || input.NoBrowser != nil || input.MCPScopes != nil
		}
		response["config"] = a.publicConfig(canEdit)
	case "system-terminal":
		a.serveTerminal(w, r, sessionKey, s)
		return
	case "events":
		if r.Header.Get("Accept") == "text/event-stream" {
			// A stream rechecks its original grant before each frame. The
			// handler's deferred unlock still owns the mutex on return.
			a.mu.Unlock()
			defer a.mu.Lock()
			a.stream(w, r, sessionKey, s)
			return
		}
		response["sequence"] = a.seq
	case "workflows", "history":
		if route == "workflows" {
			key = ""
		}
		rows, partial := ws.list(project, key, a.Live)
		p, err := page(rows, partial, q.Get("limit"), q.Get("cursor"), q.Get("state"))
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		reply(w, 200, p)
		return
	case "run":
		response["item"] = wf.summary(*selected, a.Live)
		children := []string{}
		for _, rec := range wf.History {
			if rec.Parent == selected.ID {
				children = append(children, rec.ID)
			}
		}
		if len(children) > 0 {
			response["childRunIds"] = children
		}
		response["totalAttempts"] = len(wf.History)
		if a.sessionAllows(s, "manage", now) && !wf.Suspended && wf.Revision == selected.Revision && selected.State == "failed" && wf.History[len(wf.History)-1].ID == selected.ID {
			response["canRetry"] = true
		}
	case "inspect":
		response["steps"] = inspection(selected)
		response["snapshot"] = selected.Snapshot
		response["artifacts"] = slices.Sorted(maps.Keys(selected.Artifacts))
	case "decision":
		actor := s.Subject
		if actor == "" {
			actor = s.Role
		}
		if !wf.decideWithActor(selected, input.Step, input.Op, actor, input.Note) {
			fail(w, 409, "Conflict")
			return
		}
		if !commit() {
			return
		}
		response["item"] = wf.summary(*selected, nil)
	case "system":
		response["platform"] = runtime.GOOS + "/" + runtime.GOARCH
		response["version"] = Version
		response["project"] = project
		response["uptime"] = int64(now.Sub(a.Started).Seconds())
		response["actions"] = actionFields
	case "wiki-pages":
		response["pages"] = ws.listWikiPages(project)
	case "wiki-page":
		p := ws.findWikiPage(project, q.Get("pageId"))
		if p == nil {
			fail(w, 404, "Unavailable")
			return
		}
		response["meta"] = object{"id": p.ID, "folder": p.Folder, "title": p.Title}
		response["page"] = p.latest()
		response["history"] = p.History
	case "wiki-page-save":
		actor := s.Subject
		if actor == "" {
			actor = s.Role
		}
		p, errCode := ws.saveWikiPage(project, input.PageID, input.Folder, input.Title, input.Text, input.Revision, now, actor)
		if errCode != "" {
			status := 400
			if errCode == "Conflict" || errCode == "Limit" {
				status = 409
			}
			fail(w, status, errCode)
			return
		}
		if !commit() {
			return
		}
		response["meta"] = object{"id": p.ID, "folder": p.Folder, "title": p.Title}
		response["page"] = p.latest()
		response["history"] = p.History
	case "wiki-save":
		if !validPage(input.Text) {
			fail(w, 400, "InvalidText")
			return
		}
		actor := s.Subject
		if actor == "" {
			actor = s.Role
		}
		if !wf.savePageByActor(input.Text, input.Revision, now, actor) {
			fail(w, 409, "Conflict")
			return
		}
		if !commit() {
			return
		}
		fallthrough
	case "wiki":
		response["page"] = wf.wikiPage()
		response["history"] = wf.Wiki
	case "reviews", "review":
		if !a.review(project, route, input.ReviewID, input.Op, response) {
			fail(w, 409, "Conflict")
			return
		}
	case "output":
		start := 0
		if q.Has("offset") {
			start, e = strconv.Atoi(q.Get("offset"))
			if e != nil || start < 0 {
				fail(w, 400, "OFFSET")
				return
			}
		}
		filterQ := strings.ToLower(strings.TrimSpace(q.Get("q")))
		filterStep := strings.TrimSpace(q.Get("step"))
		if len(filterQ) > 256 || (filterStep != "" && !identifier.MatchString(filterStep)) {
			fail(w, 400, "Invalid")
			return
		}
		// Always mask sensitive data BEFORE filtering or searching so queries cannot probe secrets.
		matched := make([]string, 0, len(selected.Output))
		stepPrefix := ""
		if filterStep != "" {
			stepPrefix = filterStep + " = "
		}
		for _, rawLine := range selected.Output {
			masked := sensitive.ReplaceAllString(rawLine, "[masked]")
			if stepPrefix != "" && !strings.HasPrefix(masked, stepPrefix) {
				continue
			}
			if filterQ != "" && !strings.Contains(strings.ToLower(masked), filterQ) {
				continue
			}
			matched = append(matched, masked)
		}
		start = min(len(matched), start)
		end := min(start+100, len(matched))
		lines := append([]string{}, matched[start:end]...)
		response["lines"] = lines
		response["total"] = len(selected.Output)
		response["matchedTotal"] = len(matched)
		response["offset"] = start
		response["hasPrev"] = start > 0
		response["hasNext"] = end < len(matched)
	case "new-review":
		sample, err := assets.ReadFile("web/review.yaml")
		if err != nil || Validate(string(sample)).Code != "OK" {
			fail(w, 503, "LibraryUnavailable")
			return
		}
		created := Workflow{ID: id(), Project: project, YAML: string(sample), Revision: 1}
		ws.Workflows = append(ws.Workflows, created)
		if !commit() {
			return
		}
		response["workflowId"] = created.ID
	case "library", "create":
		catalog, err := templates()
		if err != nil {
			fail(w, 503, "LibraryUnavailable")
			return
		}
		if route == "library" {
			rows := []object{}
			for _, t := range catalog {
				row := object{"id": t.ID, "category": t.Category, "title": t.Title, "description": t.Description, "sha256": t.SHA256, "steps": len(Validate(t.YAML).Steps)}
				if t.Mode != "" {
					row["mode"] = t.Mode
				}
				rows = append(rows, row)
			}
			response["templates"] = rows
			break
		}
		for _, t := range catalog {
			if input.Template != t.ID || input.Digest != t.SHA256 || input.YAML != "" {
				continue
			}
			created := Workflow{ID: id(), Project: project, YAML: t.YAML, Revision: 1}
			ws.Workflows = append(ws.Workflows, created)
			if !commit() {
				return
			}
			response["workflowId"] = created.ID
			break
		}
		if response["workflowId"] == nil {
			fail(w, 409, "TemplateChanged")
			return
		}
	case "definition":
		response["yaml"] = wf.YAML
		response["revision"] = wf.Revision
		response["validation"] = validateEditor(a.Dir, wf.YAML)
		response["revisions"] = wf.Revisions
	case "validate", "save":
		v := validateEditor(a.Dir, input.YAML)
		if route == "save" && v.Code == "OK" {
			if wf.Revision != input.Revision || wf.waiting() {
				fail(w, 409, "Conflict")
				return
			}
			actor := s.Subject
			if actor == "" {
				actor = s.Role
			}
			wf.recordRevision(wf.Revision, wf.YAML, "prior", "snapshot", now)
			wf.YAML = input.YAML
			wf.Revision++
			wf.recordRevision(wf.Revision, wf.YAML, actor, "editor", now)
			response["revision"] = wf.Revision
			response["revisions"] = wf.Revisions
			if !commit() {
				return
			}
		}
		response["validation"] = v
	case "start":
		record, err := wf.startValidated(input.Revision, input.Parent, validateEditor(a.Dir, wf.YAML))
		if err != nil {
			fail(w, 409, err.Error())
			return
		}
		if !commit() {
			return
		}
		response["item"] = wf.summary(record, nil)
	case "console":
		if s.Opened.IsZero() {
			s.Opened = now
		}
		s.Used = now
		line := map[string]string{"version": Version, "health": "API ready · local management", "help": "help · version · health · status · summary · clear"}[input.Op]
		if input.Op == "status" || input.Op == "summary" {
			line = fmt.Sprintf("%s · %s · attempt %d", wf.ID, wf.summary(*selected, a.Live).State, selected.Attempt)
		}
		if input.Op == "clear" {
			s.Lines = nil

		} else {
			s.Lines = append(s.Lines, line)
			s.Lines = s.Lines[max(0, len(s.Lines)-200):]
		}
		response["lines"] = s.Lines
	case "connections":
		grants := 0
		for _, v := range a.Sessions {
			if v.Project == project && v.Role == "extension" && now.Before(v.Until) {
				grants++
			}
		}
		response["projectId"] = project
		if a.Pair != "" && now.Before(a.Expires) {
			response["pendingId"] = a.PairHandle
		}
		response["webKit"] = object{"grants": grants, "pending": a.Pair != "" && now.Before(a.Expires)}
		// A stdio client owns its own process. Discovery here describes capabilities only.
		response["httpMcp"] = object{"enabled": a.MCPKey != "", "review": a.MCPReview, "scopes": a.httpScopes(), "tools": a.httpToolNames()}
		response["mcp"] = object{"transport": "stdio", "tools": pilot}
	case "code":
		a.Pair = id()
		a.PairHandle = id()
		response["pendingId"] = a.PairHandle
		a.Expires = now.Add(2 * time.Minute)
		response["code"] = a.Pair
	case "logout":
		delete(a.Sessions, sessionKey)
		a.killSessionShellsLocked(sessionKey, "logged out")
	case "revoke":
		a.Pair = ""
		for k, v := range a.Sessions {
			if v.Project == project && v.Role == "extension" {
				delete(a.Sessions, k)
			}
		}
	case "inventory":
		response["items"] = inventory(a.Dir)
	case "import":
		report, err := parseReport(input.Report)
		if err != nil {
			fail(w, 400, "InvalidReport")
			return
		}
		if !storeReport(&ws, project, report) {
			fail(w, 409, "Conflict")
			return
		}
		if !commit() {
			return
		}
		fallthrough
	case "reports":
		response["comparison"] = compare(ws.Reports[project])
	case "sources":
		response["sources"] = sources(a.Dir)
	case "analysis", "analyze", "steer":
		task := ws.Tasks[project]
		if route != "analysis" {
			if route == "analyze" {
				if task.State == "running" || task.State == "paused" {
					fail(w, 409, "Conflict")
					return
				}
				task = newAnalysis(compare(ws.Reports[project]), input.Budget)
			} else if input.Task != task.ID || !task.steer(input.Op, input.Instruction) {
				fail(w, 409, "Conflict")
				return
			}
			ws.Tasks[project] = task
			if !commit() {
				return
			}
			a.generation++
			if task.State == "running" {
				go a.advance(project, task.ID, sessionKey, a.generation)
			}
		}
		response["task"] = task
	}
	reply(w, 200, response)
}
