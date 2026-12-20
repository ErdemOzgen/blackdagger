package scheduler

import (
	"sync"
	"time"
)

// Remember wall minutes across an autumn clock fold. A spring gap never produces a tick.
type launchGuard struct {
	mu     sync.Mutex
	active map[string]bool
	recent map[string]time.Time
}

func (g *launchGuard) begin(key string, t time.Time) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == nil {
		g.active = make(map[string]bool)
		g.recent = make(map[string]time.Time)
	}
	if g.active[key] {
		return "ACTIVE"
	}
	for k, at := range g.recent {
		if t.Sub(at) > 3*time.Hour {
			delete(g.recent, k)
		}
	}
	minute := key + "\x00" + t.Format("200601021504")
	if _, ok := g.recent[minute]; ok {
		return "DUPLICATE_LOCAL_MINUTE"
	}
	g.recent[minute] = t
	g.active[key] = true
	return ""
}
func (g *launchGuard) finish(key string) { g.mu.Lock(); defer g.mu.Unlock(); delete(g.active, key) }
