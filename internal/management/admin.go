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
			"console", "system-terminal", "admin.sessions", "admin.audit",
		}
	case "maintainer":
		if adminSeparated {
			return []string{"summary", "manage", "masked", "evidence", "console"}
		}
		return []string{
			"summary", "manage", "masked", "evidence",
			"console", "system-terminal", "admin.sessions", "admin.audit",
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
		case "summary", "manage", "masked", "evidence", "console", "system-terminal", "admin.sessions", "admin.audit":
			return true
		}
		return false
	case "maintainer":
		switch action {
		case "summary", "manage", "masked", "evidence", "console":
			return true
		case "system-terminal", "admin.sessions", "admin.audit":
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
		"adminSeparated":      a.adminSeparated(),
		"systemTerminal":      a.SystemTerminal,
		"hostShellEnabled":    false,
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
		return 1, true
	case "revoke-others":
		n := 0
		for k, s := range a.Sessions {
			if k != currentKey && s.Project == a.Project {
				delete(a.Sessions, k)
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
