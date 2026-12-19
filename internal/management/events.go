package management

import (
	"fmt"
	"net/http"
	"time"
)

// Only transmit the authorized invalidation sequence. The client must fetch
// scoped state again, including after any dropped or out-of-order frame.
func (a *App) stream(w http.ResponseWriter, r *http.Request, key string, grant *Session) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(w)
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	previous := -1
	var last time.Time
	send := func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.Sessions[key] != grant || !grant.allows("summary", a.now()) || r.Context().Err() != nil {
			return false
		}
		if previous == a.seq && time.Since(last) < 8*time.Second {
			return true
		}
		// Serialize the short frame with revocation. Bound slow readers.
		if controller.SetWriteDeadline(time.Now().Add(500*time.Millisecond)) != nil {
			return false
		}
		var err error
		if previous == a.seq {
			_, err = fmt.Fprint(w, ": keepalive\n\n")
		} else {
			_, err = fmt.Fprintf(w, "data: {\"sequence\":%d}\n\n", a.seq)
		}
		if err != nil || controller.Flush() != nil {
			return false
		}
		previous, last = a.seq, time.Now()
		return controller.SetWriteDeadline(time.Time{}) == nil
	}
	for send() {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
		}
	}
}
