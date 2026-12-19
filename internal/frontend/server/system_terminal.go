package server

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/gottyview"
)

var safeActor = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,62}$`)

func (s *Server) auditSystemTerminal(actor, role, reason string, allowed bool) {
	if s.adminLogsDir == "" {
		return
	}
	if !safeActor.MatchString(actor) {
		actor = "anonymous"
	}
	s.auditMu.Lock()
	defer s.auditMu.Unlock()
	if os.MkdirAll(s.adminLogsDir, 0700) != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(s.adminLogsDir, "system-terminal-audit.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	_ = json.NewEncoder(f).Encode(map[string]any{
		"time":    time.Now().UTC(),
		"edition": "classic",
		"subject": actor,
		"role":    role,
		"action":  "system-terminal",
		"allowed": allowed,
		"reason":  reason,
	})
}

// The static route does not pass through the v1 authentication stack.
// Only browser Basic credentials are accepted, never an API bearer token.
// When dedicated administrator credentials (BLACKDAGGER_ADMIN_USERNAME /
// BLACKDAGGER_ADMIN_PASSWORD) are configured, only the administrator role is
// permitted to open System Terminal; the operator Basic credential is refused.
func (s *Server) handleSystemTerminal(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if !s.systemTerminal || (s.adminAuth == nil && s.basicAuth == nil) || !gottyview.Valid(r) {
		http.NotFound(w, r)
		return
	}
	name, pass, ok := r.BasicAuth()
	if !ok {
		s.auditSystemTerminal("anonymous", "anonymous", "missing_credentials", false)
		w.Header().Set("WWW-Authenticate", `Basic realm="restricted"`)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if s.adminAuth != nil {
		if subtle.ConstantTimeCompare([]byte(name), []byte(s.adminAuth.Username)) == 1 &&
			subtle.ConstantTimeCompare([]byte(pass), []byte(s.adminAuth.Password)) == 1 {
			s.auditSystemTerminal(name, "admin", "ok", true)
			gottyview.Serve(w, r, s.started, func(emit func(*gottyview.Counts) error) error { return emit(nil) })
			return
		}
		if s.basicAuth != nil &&
			subtle.ConstantTimeCompare([]byte(name), []byte(s.basicAuth.Username)) == 1 &&
			subtle.ConstantTimeCompare([]byte(pass), []byte(s.basicAuth.Password)) == 1 {
			s.auditSystemTerminal(name, "operator", "admin_role_required", false)
			w.WriteHeader(http.StatusForbidden)
			return
		}
		s.auditSystemTerminal(name, "anonymous", "invalid_credentials", false)
		w.Header().Set("WWW-Authenticate", `Basic realm="restricted"`)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if subtle.ConstantTimeCompare([]byte(name), []byte(s.basicAuth.Username)) != 1 ||
		subtle.ConstantTimeCompare([]byte(pass), []byte(s.basicAuth.Password)) != 1 {
		s.auditSystemTerminal(name, "anonymous", "invalid_credentials", false)
		w.Header().Set("WWW-Authenticate", `Basic realm="restricted"`)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	s.auditSystemTerminal(name, "operator", "ok_single_credential", true)
	gottyview.Serve(w, r, s.started, func(emit func(*gottyview.Counts) error) error { return emit(nil) })
}
