package management

import (
	"slices"
	"sync"
	"time"
)

type Budget struct {
	mu        sync.Mutex
	Remaining int
	Cancelled bool
}

func (b *Budget) Reserve(price int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Cancelled || price <= 0 || price > b.Remaining {
		return false
	}
	b.Remaining -= price
	return true
}

type Node struct {
	ID, Role, State string
	Cost            int
	Evidence        []string
}
type Analysis struct {
	ID, State, Scope, Source string
	Budget, Spent            int
	Nodes                    []Node
	Instructions             []string
	Draft                    []string
	New                      []string
}

func newAnalysis(c Comparison, limit int) Analysis {
	a := Analysis{ID: id(), State: "running", Source: c.Current, Scope: "all", Budget: max(0, min(limit, 100)), New: c.New}
	if c.Current == "" || c.Baseline == "" {
		a.State = "incomplete"
		return a
	}
	for _, role := range []string{"summarizer", "evidence reviewer", "report drafter"} {
		a.Nodes = append(a.Nodes, Node{ID: id(), Role: role, State: "waiting", Evidence: []string{c.Baseline, c.Current}})
	}
	return a
}
func (a *Analysis) steer(op, instruction string) bool {
	if a.State != "running" && a.State != "paused" {
		return false
	}
	switch op {
	case "pause":
		a.State = "paused"
	case "resume":
		a.State = "running"
	case "cancel":
		a.State = "cancelled"
	case "new":
		if !identifier.MatchString(instruction) {
			return false
		}
		if !slices.Contains(a.Instructions, instruction) {
			a.Instructions = append(a.Instructions, instruction)
			a.Scope = "new"
		}
	default:
		return false
	}
	return true
}

// Local analysis is deterministic. A provider can return an availability code only.
func (a *Analysis) step(source, mode string, provider func(string) error) {
	if a.State != "running" {
		return
	}
	if source != a.Source {
		a.State = "partial"
		return
	}
	if mode == "disabled" || mode != "local" && mode != "approved" {
		a.State = "paused"
		return
	}
	for i := range a.Nodes {
		n := &a.Nodes[i]
		if n.State != "waiting" {
			continue
		}
		b := Budget{Remaining: a.Budget - a.Spent}
		if !b.Reserve(20) {
			a.State = "budget paused"
			return
		}
		n.Cost = 20
		a.Spent += 20
		if mode == "approved" && (provider == nil || provider(n.Role) != nil) {
			a.State = "partial"
			n.State = "partial"
			return
		}
		n.State = "completed"
		if i == len(a.Nodes)-1 {
			for _, k := range a.New {
				if findingID.MatchString(k) {
					a.Draft = append(a.Draft, k)
				}
			}
			a.State = "completed"
		}
		return
	}
}
func (a *App) advance(project, task, key string, generation int) {
	for {
		time.Sleep(1100 * time.Millisecond)
		a.mu.Lock()
		ws, e := load(a.Dir)
		t := ws.Tasks[project]
		if generation != a.generation || e != nil || t.ID != task || t.State != "running" || !a.Sessions[key].allows("manage", a.now()) {
			a.mu.Unlock()
			return
		}
		t.step(compare(ws.Reports[project]).Current, "local", nil)
		ws.Tasks[project] = t
		err := save(a.Dir, ws)
		a.seq++
		a.mu.Unlock()
		if err != nil || t.State != "running" {
			return
		}
	}
}
