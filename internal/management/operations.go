package management

import (
	"fmt"
	"maps"
	"strings"
	"time"
)

type StepTrace struct {
	Name      string    `json:"name"`
	Action    string    `json:"action"`
	Depends   []string  `json:"depends"`
	State     string    `json:"state"`
	Start     time.Time `json:"startedAt,omitzero"`
	Duration  int64     `json:"durationNs"`
	Error     string    `json:"error,omitempty"`
	Actor     string    `json:"actor,omitempty"`
	Decision  string    `json:"decision,omitempty"`
	Note      string    `json:"note,omitempty"`
	DecidedAt time.Time `json:"decidedAt,omitzero"`
}

// Validation hides executable arguments from the wire. Retain the expanded
// values only inside a paused record so file edits cannot change a decision.
type pendingStep struct {
	Name, Action, Command, Script string
	With                          map[string]any
	Depends                       []string
}

func (w *Workflow) execute(r *Record, steps []Step) {
	if r.Working == nil {
		r.Working = maps.Clone(w.State)
		if r.Working == nil {
			r.Working = map[string]string{}
		}
	}
	if r.Artifacts == nil {
		r.Artifacts = map[string]string{}
	}
	r.State = "succeeded"
	for i, s := range steps {
		trace := StepTrace{Name: s.Name, Action: s.Action, Depends: s.Depends, Start: time.Now().UTC(), State: r.State}
		if s.Action == "" {
			trace.Action = "jq.filter"
		}
		start := time.Now()
		value, code := runAction(s, r.Working, w.State, r.Artifacts)
		trace.Duration = time.Since(start).Nanoseconds()
		if code != "" {
			r.State = "failed"
			trace.State = r.State
			trace.Error = code
			value = code
		}
		if s.Action == "human.task" {
			r.State = "waiting"
			trace.State = r.State
			trace.Duration = 0
			for _, next := range steps[i+1:] {
				r.Pending = append(r.Pending, pendingStep{next.Name, next.Action, next.Command, next.Script, next.With, next.Depends})
			}
		}
		r.Trace = append(r.Trace, trace)
		r.Output = append(r.Output, fmt.Sprintf("%s = %s", s.Name, sensitive.ReplaceAllString(value, "[masked]")))
		if r.State != "succeeded" {
			break
		}
	}
	if len(r.Artifacts) == 0 {
		r.Artifacts = nil
	}
	if r.State == "succeeded" {
		if len(r.Working) == 0 {
			r.Working = nil
		}
		w.State = r.Working
	}
	if r.State != "waiting" {
		r.Working = nil
	}
}
func sanitizeNote(note string) string {
	note = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(note, "\r", " "), "\n", " "))
	note = strings.ReplaceAll(note, "\x00", "")
	if len(note) > 240 {
		note = note[:240]
	}
	return sensitive.ReplaceAllString(note, "[masked]")
}

func (w *Workflow) decide(r *Record, step, op string) bool {
	return w.decideWithActor(r, step, op, "", "")
}

func (w *Workflow) decideWithActor(r *Record, step, op, actor, note string) bool {
	if w.Suspended && op != "stop" || r.State != "waiting" || len(r.Trace) == 0 || len(w.History) == 0 || w.History[len(w.History)-1].ID != r.ID {
		return false
	}
	last := &r.Trace[len(r.Trace)-1]
	if step != last.Name || last.State != "waiting" || last.Action != "human.task" {
		return false
	}
	switch op {
	case "approve":
		last.State = "succeeded"
		last.Decision = "approved"
	case "reject":
		last.State = "failed"
		last.Error = "REJECTED"
		last.Decision = "rejected"
	case "stop":
		last.State = "cancelled"
		last.Decision = "stopped"
	default:
		return false
	}
	if actor != "" {
		last.Actor = sanitizeSubject(actor, "operator")
	}
	if cleaned := sanitizeNote(note); cleaned != "" {
		last.Note = cleaned
	}
	last.DecidedAt = time.Now().UTC()
	last.Duration = max(0, time.Since(last.Start).Nanoseconds())
	r.State = last.State
	steps := []Step{}
	for _, p := range r.Pending {
		steps = append(steps, Step{Name: p.Name, Action: p.Action, Command: p.Command, Script: p.Script, With: p.With, Depends: p.Depends})
	}
	r.Pending = nil
	if op == "approve" {
		w.execute(r, steps)
	} else {
		r.Working = nil
	}
	return true
}
func inspection(r *Record) []StepTrace {
	steps := append([]StepTrace{}, r.Trace...)
	for _, s := range r.Pending {
		action := s.Action
		if action == "" {
			action = "jq.filter"
		}
		steps = append(steps, StepTrace{Name: s.Name, Depends: s.Depends, Action: action, State: "pending"})
	}
	return steps
}
