// Package management is a portable local read model and restricted JSON workflow editor.
// It has no imports from the Unix execution engine.
package management

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/atomicfile"
)

const Version = "3.0.0-local"
const MaxBytes = 1 << 20

var identifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,62}$`)
var sensitive = regexp.MustCompile(`(?i)QA_PRIVATE_[0-9]+|(?:password|authorization|token|secret|cookie)\s*[:=].*`)

func id() string { return rand.Text() }

type Summary struct {
	Project   string    `json:"projectId"`
	Workflow  string    `json:"workflowId"`
	Run       string    `json:"runId,omitempty"`
	Attempt   int       `json:"attempt"`
	Parent    string    `json:"parentRunId,omitempty"`
	Revision  int       `json:"revision"`
	State     string    `json:"state"`
	Last      string    `json:"lastKnownState,omitempty"`
	Source    string    `json:"source"`
	Observed  time.Time `json:"observedAt"`
	Stale     bool      `json:"stale"`
	Partial   bool      `json:"partial"`
	Suspended bool      `json:"suspended"`
}
type WorkflowRevision struct {
	Revision int       `json:"revision"`
	YAML     string    `json:"yaml"`
	At       time.Time `json:"at"`
	Actor    string    `json:"actor,omitempty"`
	Source   string    `json:"source,omitempty"`
}

type Workflow struct {
	Project, ID, YAML string
	Revision          int
	Suspended         bool
	History           []Record
	State             map[string]string  `json:",omitempty"`
	Wiki              []WikiRevision     `json:",omitempty"`
	Revisions         []WorkflowRevision `json:",omitempty"`
}

func (w *Workflow) recordRevision(rev int, yamlText, actor, source string, at time.Time) {
	if rev < 1 || yamlText == "" {
		return
	}
	for _, existing := range w.Revisions {
		if existing.Revision == rev {
			return
		}
	}
	w.Revisions = append(w.Revisions, WorkflowRevision{
		Revision: rev,
		YAML:     yamlText,
		At:       at.UTC(),
		Actor:    actor,
		Source:   source,
	})
	if len(w.Revisions) > 20 {
		w.Revisions = w.Revisions[len(w.Revisions)-20:]
	}
}
type Record struct {
	ID, Parent, State string
	Attempt, Revision int
	At                time.Time
	Output            []string
	Snapshot          string        `json:",omitempty"`
	Trace             []StepTrace   `json:",omitempty"`
	Pending           []pendingStep `json:",omitempty"`
	// Preserve an empty pending state across restarts after deletion of the last key.
	Working   map[string]string `json:",omitzero"`
	Artifacts map[string]string `json:",omitempty"`
}
type Workspace struct {
	Schema    int
	Workflows []Workflow
	Reports   map[string][]Report
	Tasks     map[string]Analysis
	Pages     []WikiPage `json:",omitempty"`
}
type Live func(project, workflow, run string) (string, bool)

func (w Workflow) summary(r Record, live Live) Summary {
	s := Summary{Project: w.Project, Workflow: w.ID, Run: r.ID, Attempt: r.Attempt, Parent: r.Parent, Revision: r.Revision, State: r.State, Source: "history", Observed: r.At, Suspended: w.Suspended}
	if r.ID == "" {
		s.State = "idle"
		s.Revision = w.Revision
		s.Source = "definition"
	}
	if r.State == "running" {
		s.Last = r.State
		s.Stale = true
		s.State = "unknown"
		if live != nil {
			if state, ok := live(w.Project, w.ID, r.ID); ok && validState(state) {
				s.State = state
				s.Source = "live"
				s.Stale = false
				s.Observed = time.Now().UTC()
			}
		}
	}
	return s
}
func validState(s string) bool {
	switch s {
	case "succeeded", "failed", "running", "cancelled", "waiting":
		return true
	}
	return false
}
func (ws *Workspace) find(project, key string) *Workflow {
	for i, w := range ws.Workflows {
		if w.Project == project && w.ID == key {
			return &ws.Workflows[i]
		}
	}
	return nil
}
func (ws *Workspace) list(project, key string, live Live) ([]Summary, bool) {
	out := []Summary{}
	partial := false
	for _, w := range ws.Workflows {
		if w.Project != project || (key != "" && w.ID != key) {
			continue
		}
		if !identifier.MatchString(w.ID) || sensitive.MatchString(w.ID) || w.Revision < 1 {
			partial = true
			continue
		}
		if key == "" && len(w.History) == 0 {
			out = append(out, w.summary(Record{}, live))
			continue
		}
		for i := len(w.History) - 1; i >= 0; i-- {
			r := w.History[i]
			if sensitive.MatchString(r.ID) || sensitive.MatchString(r.Parent) || !validState(r.State) || !identifier.MatchString(r.ID) || (r.Parent != "" && !identifier.MatchString(r.Parent)) || r.At.IsZero() {
				partial = true
				continue
			}
			s := w.summary(r, live)
			if key == "" {
				s.Revision = w.Revision
			}
			out = append(out, s)
			if key == "" {
				break
			}
		}
	}
	return out, partial
}

type Page struct {
	Schema  int            `json:"schema"`
	Items   []Summary      `json:"items"`
	Next    string         `json:"next,omitempty"`
	Counts  map[string]int `json:"counts"`
	Partial bool           `json:"partial"`
}

func page(rows []Summary, partial bool, limit, cursor, filter string) (Page, error) {
	p := Page{Schema: 2, Partial: partial, Counts: map[string]int{}}
	n := 100
	var err error
	if limit != "" {
		n, err = strconv.Atoi(limit)
	}
	if err != nil || n < 1 || n > 100 {
		return p, errors.New("LIMIT")
	}
	start := 0
	items := []Summary{}
	for _, s := range rows {
		p.Counts[s.State]++
		if filter == "" || filter == s.State {
			items = append(items, s)
		}
	}
	if cursor != "" {
		found := false
		for i, s := range items {
			if cursor == s.Workflow+"."+s.Run {
				start = i + 1
				found = true
				break
			}
		}
		if !found {
			return p, errors.New("CURSOR")
		}
	}
	end := min(len(items), start+n)
	p.Items = items[start:end]
	if end < len(items) {
		last := items[end-1]
		p.Next = last.Workflow + "." + last.Run
	}
	return p, nil
}
func save(dir string, ws Workspace) error {
	data, e := json.Marshal(ws)
	if e != nil {
		return e
	}
	return atomicfile.Replace(filepath.Join(dir, "workspace.json"), data)
}
func load(dir string) (Workspace, error) {
	var ws Workspace
	b, err := os.ReadFile(filepath.Join(dir, "workspace.json"))
	if err != nil {
		return ws, err
	}
	if json.Unmarshal(b, &ws) != nil || ws.Schema != 2 {
		return ws, errors.New("INCOMPATIBLE")
	}
	if ws.Reports == nil {
		ws.Reports = map[string][]Report{}
	}
	if ws.Tasks == nil {
		ws.Tasks = map[string]Analysis{}
	}
	return ws, nil
}
func Open(dir string) (Workspace, error) {
	ws, err := load(dir)
	if !os.IsNotExist(err) {
		return ws, err
	}
	sample, err := assets.ReadFile("web/success.yaml")
	if err != nil {
		return ws, err
	}
	ws = Workspace{Schema: 2, Workflows: []Workflow{{ID: "demo", Project: "Alpha", Revision: 1, YAML: string(sample)}}}
	if err = save(dir, ws); err != nil {
		return ws, err
	}
	return load(dir)
}
func (w *Workflow) start(revision int, parent string) (Record, error) {
	return w.startValidated(revision, parent, Validate(w.YAML))
}
func (w *Workflow) startValidated(revision int, parent string, v Validation) (Record, error) {
	if revision != w.Revision || w.Suspended {
		return Record{}, errors.New("CONFLICT")
	}
	r := Record{ID: id(), Revision: revision, At: time.Now().UTC(), State: "succeeded", Attempt: 1}
	if n := len(w.History); n > 0 {
		last := w.History[n-1]
		if last.State == "running" || last.State == "waiting" {
			return Record{}, errors.New("ACTIVE")
		}
		if parent != "" {
			if last.ID != parent {
				return Record{}, errors.New("PARENT")
			}
			r.Parent = parent
			r.Attempt = last.Attempt + 1
		}
	} else if parent != "" {
		return Record{}, errors.New("PARENT")
	}

	if v.Code != "OK" {
		return Record{}, errors.New(v.Code)
	}
	r.Snapshot = w.YAML
	w.execute(&r, v.Steps)
	w.History = append(w.History, r)
	return r, nil
}

// A local producer may publish a short-lived observation. Never rewrite historical records.
func localObservation(dir string) Live {
	return func(project, workflow, run string) (string, bool) {
		data, err := bounded(filepath.Join(dir, "observation.json"))
		var s Summary
		if err != nil || json.Unmarshal(data, &s) != nil {
			return "", false
		}
		age := time.Since(s.Observed)
		return s.State, s.Project == project && s.Workflow == workflow && s.Run == run && age >= 0 && age < 30*time.Second
	}
}
