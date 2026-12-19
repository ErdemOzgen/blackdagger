package management

import (
	"io"
	"net/http"

	"github.com/ErdemOzgen/blackdagger/internal/gottyview"
)

func (a *App) terminalGuard(key string, grant *Session) gottyview.Guard {
	project := grant.Project
	return func(emit func(*gottyview.Counts) error) error {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.Sessions[key] != grant || grant.Project != project || !a.sessionAllows(grant, "system-terminal", a.now()) || !a.hasBrowserAuth() || !a.SystemTerminal {
			return io.EOF
		}
		ws, err := load(a.Dir)
		if err != nil {
			return err
		}
		rows, partial := ws.list(project, "", a.Live)
		counts := gottyview.Counts{Total: len(rows), Partial: partial}
		for _, row := range rows {
			switch row.State {
			case "running":
				counts.Running++
			case "waiting":
				counts.Waiting++
			case "succeeded":
				counts.Succeeded++
			case "failed":
				counts.Failed++
			case "cancelled":
				counts.Cancelled++
			case "idle":
				counts.Idle++
			default:
				counts.Unknown++
			}
		}
		return emit(&counts)
	}
}

// ServeHTTP holds the application mutex. Release it between samples so
// that normal work, including logout, can proceed while the panel is open.
func (a *App) serveTerminal(w http.ResponseWriter, r *http.Request, key string, grant *Session) {
	guard := a.terminalGuard(key, grant)
	a.mu.Unlock()
	defer a.mu.Lock()
	gottyview.Serve(w, r, a.Started, guard)
}
