package management

import (
	"sort"
	"time"
)

type proposal struct {
	ID       string    `json:"id"`
	Project  string    `json:"projectId"`
	Workflow string    `json:"workflowId"`
	Revision int       `json:"revision"`
	Op       string    `json:"op"`
	Before   string    `json:"before,omitempty"`
	After    string    `json:"after,omitempty"`
	Last     string    `json:"lastRunId,omitempty"`
	Step     string    `json:"step,omitempty"`
	Approved bool      `json:"approved"`
	Expires  time.Time `json:"expires"`
}

func (w *Workflow) waiting() bool {
	return len(w.History) > 0 && w.History[len(w.History)-1].State == "waiting"
}
func (w *Workflow) latest() Record {
	if n := len(w.History); n != 0 {
		return w.History[n-1]
	}
	return Record{}
}
func (p *proposal) matches(w *Workflow) bool {
	if w == nil || p.Project != w.Project || p.Workflow != w.ID {
		return false
	}
	if p.Op == "wiki" {
		return p.Revision == w.wikiPage().Revision && p.Before == w.wikiPage().Text && validPage(p.After)
	}
	if p.Revision != w.Revision || p.Before != w.YAML {
		return false
	}
	last := w.latest()
	switch p.Op {
	case "workflow":
		return !w.waiting() && len(p.After) <= 65536 && !sensitive.MatchString(p.After) && Validate(p.After).Code == "OK"
	case "start", "retry":
		// Only fully self-contained definitions can be authorized by a preview.
		return last.ID == p.Last && !w.Suspended && last.State != "running" && !w.waiting() &&
			(p.Op == "start" || last.State == "failed" && last.Revision == w.Revision) && Validate(w.YAML).Code == "OK"
	case "stop":
		return w.waiting() && last.ID == p.Last && len(last.Trace) > 0 && last.Trace[len(last.Trace)-1].Name == p.Step
	}
	return false
}
func (a *App) expireReviews() {
	for k, p := range a.proposals {
		if !a.now().Before(p.Expires) {
			delete(a.proposals, k)
		}
	}
}
func (a *App) preview(w *Workflow, op string, rev int, text, run string) (any, bool) {
	if !a.MCPReview {
		return nil, false
	}
	a.expireReviews()
	if len(a.proposals) >= 32 {
		return nil, false
	}
	p := &proposal{ID: id(), Project: w.Project, Workflow: w.ID, Op: op, Revision: rev, Before: w.YAML, After: text, Expires: a.now().UTC().Add(5 * time.Minute)}
	switch op {
	case "wiki":
		p.Before = w.wikiPage().Text
	case "start":
		if run != "" {
			return nil, false
		}
		p.Last = w.latest().ID
	case "retry", "stop":
		if run == "" {
			return nil, false
		}
		p.Last = run
		if last := w.latest(); op == "stop" && len(last.Trace) > 0 {
			p.Step = last.Trace[len(last.Trace)-1].Name
		}
	}
	if !p.matches(w) {
		return nil, false
	}
	if a.proposals == nil {
		a.proposals = map[string]*proposal{}
	}
	a.proposals[p.ID] = p
	return object{"reviewId": p.ID, "workflowId": p.Workflow, "op": p.Op, "revision": p.Revision, "expires": p.Expires, "requiresHumanApproval": true}, true
}
func (a *App) review(project, route, key, op string, res object) bool {
	a.expireReviews()
	if route == "review" {
		p := a.proposals[key]
		if p == nil || p.Project != project {
			return false
		}
		switch op {
		case "approve":
			p.Approved = true
		case "reject":
			delete(a.proposals, key)
		default:
			return false
		}
	}
	list := []*proposal{}
	for _, p := range a.proposals {
		if p.Project == project {
			list = append(list, p)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Expires.Before(list[j].Expires) })
	res["reviews"] = list
	return true
}
func (a *App) apply(ws *Workspace, key string) (any, bool) {
	a.expireReviews()
	p := a.proposals[key]
	if !a.MCPReview || p == nil || !p.Approved || p.Project != a.Project {
		return nil, false
	}
	delete(a.proposals, key)
	w := ws.find(a.Project, p.Workflow)
	if !p.matches(w) {
		return nil, false
	}
	out := object{"applied": true, "workflowId": w.ID, "operation": p.Op}
	switch p.Op {
	case "workflow":
		w.recordRevision(w.Revision, w.YAML, "prior", "snapshot", a.now())
		w.YAML = p.After
		w.Revision++
		w.recordRevision(w.Revision, w.YAML, "mcp-approved", "mcp", a.now())
		out["revision"] = w.Revision
	case "wiki":
		if !w.savePage(p.After, p.Revision, a.now()) {
			return nil, false
		}
		out["revision"] = w.wikiPage().Revision
	case "start", "retry":
		parent := ""
		if p.Op == "retry" {
			parent = p.Last
		}
		r, err := w.start(w.Revision, parent)
		if err != nil {
			return nil, false
		}
		out["item"] = w.summary(r, nil)
	case "stop":
		r := &w.History[len(w.History)-1]
		if !w.decide(r, p.Step, "stop") {
			return nil, false
		}
		out["item"] = w.summary(*r, nil)
	default:
		return nil, false
	}
	if save(a.Dir, *ws) != nil {
		return nil, false
	}
	a.seq++
	return out, true
}
