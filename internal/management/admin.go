package management

import (
	"bufio"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	adminMaxLifetime  = 30 * time.Minute
	adminIdleTimeout  = 5 * time.Minute
	bootstrapTTL      = 2 * time.Minute
	defaultAdminUser  = "admin"
	maxAdminAuditRows = 100
)

func sanitizeSubject(name, fallback string) string {
	name = strings.TrimSpace(name)
	if name != "" && identifier.MatchString(name) && !sensitive.MatchString(name) {
		return name
	}
	return fallback
}

func permissionsFor(role string, adminSeparated bool) []string {
	switch role {
	case "admin":
		return []string{
			"summary", "manage", "masked", "evidence",
			"console", "system-terminal", "host-shell", "admin.sessions", "admin.audit",
		}
	case "maintainer":
		if adminSeparated {
			return []string{"summary", "manage", "masked", "evidence", "console"}
		}
		return []string{
			"summary", "manage", "masked", "evidence",
			"console", "system-terminal", "host-shell", "admin.sessions", "admin.audit",
		}
	case "viewer", "extension", "mcp":
		return []string{"summary"}
	default:
		return nil
	}
}

func roleCeiling(role, action string, adminSeparated bool) bool {
	switch role {
	case "viewer", "extension", "mcp":
		return action == "summary"
	case "admin":
		switch action {
		case "summary", "manage", "masked", "evidence", "console", "system-terminal", "host-shell", "admin.sessions", "admin.audit":
			return true
		}
		return false
	case "maintainer":
		switch action {
		case "summary", "manage", "masked", "evidence", "console":
			return true
		case "system-terminal", "host-shell", "admin.sessions", "admin.audit":
			return !adminSeparated
		}
		return false
	default:
		return false
	}
}

func (a *App) adminName() string {
	if a.AdminUser != "" && identifier.MatchString(a.AdminUser) {
		return a.AdminUser
	}
	return defaultAdminUser
}

func (a *App) adminSeparated() bool {
	return a.AdminPassword != ""
}

func (a *App) hasBrowserAuth() bool {
	return a.Password != "" || a.AdminPassword != ""
}

// authenticateBasic verifies HTTP Basic credentials against either the
// dedicated administrator secret or the regular operator secret.
// When a dedicated admin credential is configured, the admin username is
// reserved exclusively for the admin password to prevent role confusion.
func (a *App) authenticateBasic(r *http.Request) (role, subject string, ok bool) {
	user, pass, valid := r.BasicAuth()
	if !valid {
		return "", "", false
	}
	adminUser := a.adminName()
	if a.AdminPassword != "" {
		if subtle.ConstantTimeCompare([]byte(user), []byte(adminUser)) == 1 &&
			subtle.ConstantTimeCompare([]byte(pass), []byte(a.AdminPassword)) == 1 {
			return "admin", sanitizeSubject(adminUser, "admin"), true
		}
		if subtle.ConstantTimeCompare([]byte(user), []byte(adminUser)) == 1 {
			return "", "", false
		}
	}
	if a.Password != "" && subtle.ConstantTimeCompare([]byte(pass), []byte(a.Password)) == 1 {
		return a.Role, sanitizeSubject(user, a.Role), true
	}
	return "", "", false
}

func (a *App) newSession(role, subject string) string {
	k := id()
	now := a.now()
	ttl := 8 * time.Hour
	var idle time.Duration
	if role == "admin" {
		ttl = adminMaxLifetime
		idle = adminIdleTimeout
	}
	handle := "S-" + id()
	if len(handle) > 12 {
		handle = handle[:12]
	}
	a.Sessions[k] = &Session{
		ID:          handle,
		Subject:     sanitizeSubject(subject, role),
		Role:        role,
		Project:     a.Project,
		Permissions: permissionsFor(role, a.adminSeparated()),
		Created:     now,
		LastActive:  now,
		IdleTimeout: idle,
		Until:       now.Add(ttl),
	}
	return k
}

func (a *App) pruneSessions(now time.Time) {
	for k, s := range a.Sessions {
		if s == nil || !now.Before(s.Until) || (s.IdleTimeout > 0 && !s.LastActive.IsZero() && !now.Before(s.LastActive.Add(s.IdleTimeout))) {
			delete(a.Sessions, k)
		}
	}
}

func (a *App) adminSessions(ws *Workspace, currentKey string, now time.Time) object {
	a.pruneSessions(now)
	type sessionRow struct {
		ID            string   `json:"id"`
		Subject       string   `json:"subject"`
		Role          string   `json:"role"`
		Project       string   `json:"projectId"`
		Permissions   []string `json:"permissions"`
		CreatedAt     string   `json:"createdAt,omitempty"`
		LastActiveAt  string   `json:"lastActiveAt,omitempty"`
		ExpiresAt     string   `json:"expiresAt"`
		IdleExpiresAt string   `json:"idleExpiresAt,omitempty"`
		Current       bool     `json:"current"`
	}
	rows := []sessionRow{}
	for k, s := range a.Sessions {
		if s.Project != a.Project {
			continue
		}
		handle := s.ID
		if handle == "" {
			handle = "S-legacy"
		}
		subject := s.Subject
		if subject == "" {
			subject = s.Role
		}
		perms := s.Permissions
		if len(perms) == 0 {
			perms = permissionsFor(s.Role, a.adminSeparated())
		}
		row := sessionRow{
			ID:          handle,
			Subject:     subject,
			Role:        s.Role,
			Project:     s.Project,
			Permissions: perms,
			ExpiresAt:   s.Until.UTC().Format(time.RFC3339),
			Current:     k == currentKey,
		}
		if !s.Created.IsZero() {
			row.CreatedAt = s.Created.UTC().Format(time.RFC3339)
		}
		if !s.LastActive.IsZero() {
			row.LastActiveAt = s.LastActive.UTC().Format(time.RFC3339)
			if s.IdleTimeout > 0 {
				row.IdleExpiresAt = s.LastActive.Add(s.IdleTimeout).UTC().Format(time.RFC3339)
			}
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Current != rows[j].Current {
			return rows[i].Current
		}
		return rows[i].ExpiresAt > rows[j].ExpiresAt
	})

	recent := []object{}
	if ws != nil {
		summaries, _ := ws.list(a.Project, "", a.Live)
		for _, item := range summaries {
			if item.Run == "" {
				continue
			}
			recent = append(recent, object{
				"workflowId": item.Workflow,
				"runId":      item.Run,
				"state":      item.State,
				"attempt":    item.Attempt,
				"observedAt": item.Observed.UTC().Format(time.RFC3339),
			})
			if len(recent) >= 10 {
				break
			}
		}
	}
	return object{
		"sessions":            rows,
		"shells":              a.listShells(),
		"adminSeparated":      a.adminSeparated(),
		"systemTerminal":      a.SystemTerminal,
		"hostShellEnabled":    a.hostShellEnabled(),
		"maxAdminLifetimeSec": int(adminMaxLifetime.Seconds()),
		"idleTimeoutSec":      int(adminIdleTimeout.Seconds()),
		"recentRuns":          recent,
	}
}

func (a *App) adminRevoke(currentKey, targetID, op string) (int, bool) {
	switch op {
	case "revoke-self":
		if _, ok := a.Sessions[currentKey]; !ok {
			return 0, false
		}
		delete(a.Sessions, currentKey)
		a.killSessionShellsLocked(currentKey, "session ended")
		return 1, true
	case "revoke-others":
		n := 0
		for k, s := range a.Sessions {
			if k != currentKey && s.Project == a.Project {
				delete(a.Sessions, k)
				a.killSessionShellsLocked(k, "session revoked by admin")
				n++
			}
		}
		a.Pair = ""
		return n, true
	case "", "revoke":
		if targetID == "" {
			return 0, false
		}
		for k, s := range a.Sessions {
			if s.Project == a.Project && s.ID == targetID {
				delete(a.Sessions, k)
				a.killSessionShellsLocked(k, "session revoked by admin")
				return 1, true
			}
		}
		return 0, false
	default:
		return 0, false
	}
}

func (a *App) adminAudit(limit int) ([]object, error) {
	if limit < 1 || limit > maxAdminAuditRows {
		limit = 50
	}
	f, err := os.Open(filepath.Join(a.Dir, "audit.jsonl"))
	if err != nil {
		if os.IsNotExist(err) {
			return []object{}, nil
		}
		return nil, err
	}
	defer f.Close()
	ring := make([]object, 0, limit)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 4096), 65536)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var entry object
		if json.Unmarshal([]byte(line), &entry) != nil {
			continue
		}
		clean := object{
			"time":    entry["time"],
			"role":    entry["role"],
			"action":  entry["action"],
			"allowed": entry["allowed"],
		}
		if sub, ok := entry["subject"].(string); ok && sub != "" {
			clean["subject"] = sub
		}
		if sid, ok := entry["session"].(string); ok && sid != "" {
			clean["session"] = sid
		}
		ring = append(ring, clean)
		if len(ring) > limit {
			ring = ring[1:]
		}
	}
	slices.Reverse(ring)
	return ring, sc.Err()
}

// IssueBootstrap creates a single-use, short-lived loopback unlock token for
// zero-friction browser startup (`blackdagger start-all`).
func (a *App) IssueBootstrap(role, subject string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	tok, err := randomHexKey()
	if err != nil {
		tok = id() + id()
	}
	a.bootstrapToken = tok
	a.bootstrapRole = role
	a.bootstrapSubject = sanitizeSubject(subject, role)
	a.bootstrapUntil = a.now().Add(bootstrapTTL)
	return tok
}

func (a *App) consumeBootstrap(token string, now time.Time) (role, subject string, ok bool) {
	if token == "" || a.bootstrapToken == "" || !now.Before(a.bootstrapUntil) {
		return "", "", false
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(a.bootstrapToken)) != 1 {
		return "", "", false
	}
	role, subject = a.bootstrapRole, a.bootstrapSubject
	a.bootstrapToken = ""
	a.bootstrapRole = ""
	a.bootstrapSubject = ""
	a.bootstrapUntil = time.Time{}
	return role, subject, true
}

func (a *App) validBrowserCookie(r *http.Request, now time.Time) (role, subject string, ok bool) {
	c, err := r.Cookie("bd")
	if err != nil || c.Value == "" {
		return "", "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pruneSessions(now)
	s := a.Sessions[c.Value]
	if s == nil || !s.CookieAuth || s.Role == "extension" || s.Role == "mcp" || !now.Before(s.Until) {
		return "", "", false
	}
	if s.IdleTimeout > 0 && !s.LastActive.IsZero() && !now.Before(s.LastActive.Add(s.IdleTimeout)) {
		return "", "", false
	}
	sub := s.Subject
	if sub == "" {
		sub = s.Role
	}
	return s.Role, sub, true
}

func (a *App) configFilePath() string {
	if a.ConfigPath != "" {
		return a.ConfigPath
	}
	return filepath.Join(a.Dir, DefaultConfigName)
}

func (a *App) publicConfig(canEdit bool) object {
	cfgPath := a.configFilePath()
	diskCfg, exists, err := LoadConfigFile(cfgPath)
	port := a.ConfigPort
	if port == 0 && exists && diskCfg.Port != nil {
		port = *diskCfg.Port
	}
	base := a.Base
	if exists && diskCfg.Base != "" {
		base = diskCfg.Base
	}
	sysTerm := a.SystemTerminal
	if exists && diskCfg.SystemTerminal != nil {
		sysTerm = *diskCfg.SystemTerminal
	}
	hostShell := a.HostShell
	if exists && diskCfg.HostShell != nil {
		hostShell = *diskCfg.HostShell
	}
	if a.Container {
		hostShell = false
	}
	mcpEnabled := a.MCPKey != ""
	if exists && diskCfg.MCP.Enabled != nil {
		mcpEnabled = *diskCfg.MCP.Enabled
	}
	mcpReview := a.MCPReview
	if exists && diskCfg.MCP.Review != nil {
		mcpReview = *diskCfg.MCP.Review
	}
	noBrowser := a.NoBrowser
	if exists && diskCfg.NoBrowser != nil {
		noBrowser = *diskCfg.NoBrowser
	}
	var scopes []string
	if exists && len(diskCfg.MCP.Scopes) > 0 {
		scopes = append([]string(nil), diskCfg.MCP.Scopes...)
	} else {
		if a.MCPEvidence {
			scopes = append(scopes, "evidence")
		}
		if a.MCPInventory {
			scopes = append(scopes, "inventory")
		}
		if a.MCPDocs {
			scopes = append(scopes, "docs")
		}
	}
	if scopes == nil {
		scopes = []string{}
	}
	mode := a.Mode
	if mode == "" {
		mode = "standard"
	}
	return object{
		"mode":            mode,
		"configFile":      filepath.Base(cfgPath),
		"configExists":    exists && err == nil,
		"autoProvisioned": a.AutoProvisioned,
		"canEdit":         canEdit,
		"port":            port,
		"base":            base,
		"noBrowser":       noBrowser,
		"systemTerminal":  sysTerm,
		"hostShell":       hostShell,
		"container":       a.Container,
		"adminSeparated":  a.adminSeparated(),
		"adminUser":       a.adminName(),
		"mcpEnabled":      mcpEnabled,
		"mcpReview":       mcpReview,
		"mcpScopes":       scopes,
		"active": object{
			"systemTerminal": a.SystemTerminal,
			"hostShell":      a.hostShellEnabled(),
			"activeShells":   len(a.shells),
			"mcpEnabled":     a.MCPKey != "",
			"mcpReview":      a.MCPReview,
			"mcpTools":       len(a.httpToolNames()),
			"mcpScopes":      a.httpScopes(),
		},
	}
}

func (a *App) saveUserConfig(port *int, base string, sysTerm, hostShell, mcpEnabled, mcpReview, noBrowser *bool, scopes []string) error {
	cfgPath := a.configFilePath()
	cfg, exists, err := LoadConfigFile(cfgPath)
	if err != nil {
		return err
	}
	if !exists {
		cfg = DefaultAllInOneConfig()
	}
	if port != nil {
		cfg.Port = intPtr(*port)
	}
	if base != "" {
		cfg.Base = base
	}
	if sysTerm != nil {
		cfg.SystemTerminal = boolPtr(*sysTerm)
	}
	if hostShell != nil {
		enabled := *hostShell && !a.Container
		cfg.HostShell = boolPtr(enabled)
	}
	if mcpEnabled != nil {
		cfg.MCP.Enabled = boolPtr(*mcpEnabled)
	}
	if mcpReview != nil {
		cfg.MCP.Review = boolPtr(*mcpReview)
	}
	if noBrowser != nil {
		cfg.NoBrowser = boolPtr(*noBrowser)
	}
	if scopes != nil {
		parsed, _, _, _, parseErr := ParseScopes(scopes)
		if parseErr != nil {
			return parseErr
		}
		if parsed == nil {
			parsed = []string{}
		}
		cfg.MCP.Scopes = parsed
	}
	if err := SaveConfigFile(cfgPath, cfg); err != nil {
		return err
	}
	if hostShell != nil && !a.Container {
		a.HostShell = *hostShell
		if !a.HostShell {
			a.killAllShellsLocked("host shell disabled by admin")
		}
	}
	return nil
}
