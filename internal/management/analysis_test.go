package management

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fixtures(t *testing.T) []Report {
	b, e := os.ReadFile("testdata/reports.json")
	must(t, e == nil)
	var x struct{ Baseline, Current json.RawMessage }
	must(t, json.Unmarshal(b, &x) == nil)
	a, e := parseReport(x.Baseline)
	must(t, e == nil)
	c, e := parseReport(x.Current)
	must(t, e == nil)
	return []Report{a, c}
}
func TestR01R02R04(t *testing.T) {
	a, k := testApp(t)
	ws, _ := load(a.Dir)
	reports := fixtures(t)
	for _, r := range []Report{reports[0], reports[0], reports[1]} {
		must(t, storeReport(&ws, "Alpha", r))
	}
	must(t, len(ws.Reports["Alpha"]) == 2 && storeReport(&ws, "Beta", reports[0]))
	d := compare(ws.Reports["Alpha"])
	must(t, d.Partial && d.New[0] == "F-03" && d.Continuing[0] == "F-02" && d.Unresolved[0] == "F-01" && len(d.Closed) == 0 && compare(ws.Reports["Beta"]).Current == "")
	for _, r := range reports {
		results := []object{}
		for _, f := range r.Items {
			results = append(results, object{"ruleId": f.Rule, "properties": object{"id": f.ID, "location": f.Location}})
		}
		b, _ := json.Marshal(object{"version": "2.1.0", "runs": []object{{"automationDetails": object{"id": r.ID}, "properties": object{"partial": r.Partial}, "results": results}}})
		sarif, e := parseReport(b)
		must(t, e == nil && storeReport(&ws, "Alpha", sarif))
	}
	read := func() string { b, _ := os.ReadFile(filepath.Join(a.Dir, "workspace.json")); return string(b) }
	prev := read()
	for _, bad := range []string{"{", `{"report":{"$ref":"https://invalid.invalid"}}`, strings.Repeat("x", MaxBytes+1), `{"report":{"id":"X-1","items":[],"secret":"QA_PRIVATE_47"}}`} {
		must(t, call(a, k, "import", bad).Code == 400 && read() == prev)
	}
}
func TestR03R05R09(t *testing.T) {
	dir := t.TempDir()
	input := object{"selected": "one", "runs": []object{{"repo": "two"}, {"repo": "one", "expired": true}}, "before": object{"components": []object{{"name": "a"}, {"name": "b"}}}, "after": object{"packages": []object{{"name": "a", "licenseDeclared": "NOASSERTION"}}}, "api": object{"item": []object{{"request": object{"method": "GET", "url": "QA_PRIVATE_47"}, "script": "QA_PRIVATE_47"}}}}
	store := func() object {
		b, _ := json.Marshal(input)
		os.WriteFile(filepath.Join(dir, "sources.json"), b, 0600)
		return sources(dir)
	}
	s := store()
	out, _ := json.Marshal(s)
	must(t, s["artifact"] == "expired" && s["removedComponents"] == 1 && s["unknownLicenses"] == 1 && s["inventory"] == "unverified" && s["operationDelta"] == 1 && !bytes.Contains(out, []byte("QA_PRIVATE_47")))
	input["selected"] = "three"
	must(t, store()["artifact"] == "unknown")
}
func TestA07Access(t *testing.T) {
	for _, name := range []string{"foreign_project", "foreign_run", "unauthorized_count", "foreign_cursor", "revoked", "expired", "raw_parameter", "raw_log", "console", "unlisted"} {
		t.Run(name, func(t *testing.T) {
			a, _ := testApp(t)
			ws, _ := load(a.Dir)
			w := ws.Workflows[0]
			w.Project = "Beta"
			w.ID = "restricted"
			w.History = []Record{{ID: "other", State: "succeeded", At: time.Now(), Output: []string{"QA_PRIVATE_47"}}}
			ws.Workflows = append(ws.Workflows, w)
			s := &Session{Project: "Alpha", Role: "mcp", Until: time.Now().Add(time.Hour)}
			request := "list_workflows"
			args := map[string]string{}
			switch name {
			case "foreign_project":
				args["projectId"] = "Beta"
			case "foreign_run":
				request = "get_run_summary"
				args["workflowId"] = "demo"
				args["runId"] = "other"
			case "unauthorized_count":
				args["projectId"] = "Beta"
				args["count"] = "all"
			case "foreign_cursor":
				args["cursor"] = "restricted.other"
			case "revoked":
				s = nil
			case "expired":
				s.Until = time.Now()
			case "raw_parameter":
				args["params"] = "raw"
			case "raw_log":
				request = "get_raw_log"
			case "console":
				request = "console"
			case "unlisted":
				request = "start"
			}
			before, _ := json.Marshal(ws)
			result, ok := tool(&ws, s, request, args, nil)
			after, _ := json.Marshal(ws)
			b, _ := json.Marshal(result)
			must(t, !ok && bytes.Equal(before, after) && !bytes.Contains(b, []byte("QA_PRIVATE")) && !bytes.Contains(b, []byte("restricted")) && !bytes.Contains(b, []byte("Alpha")))
		})
	}
}
func TestA07Evidence(t *testing.T) {
	for _, name := range []string{"missing_baseline", "expired_source", "corrupt_row", "duplicate", "partial", "conflict", "stale", "missing_parent", "unsupported", "revision"} {
		t.Run(name, func(t *testing.T) {
			r := fixtures(t)
			a, k := testApp(t)
			ws, _ := load(a.Dir)
			task := newAnalysis(compare(r), 100)
			switch name {
			case "missing_baseline":
				must(t, newAnalysis(compare(r[1:]), 100).State == "incomplete")
			case "expired_source":
				os.WriteFile(filepath.Join(a.Dir, "sources.json"), []byte(`{"selected":"repo","runs":[{"repo":"repo","expired":true}]}`), 0600)
				must(t, sources(a.Dir)["artifact"] == "expired")
			case "corrupt_row":
				_, err := parseReport([]byte(`{"id":"D-01","items":[{}]}`))
				must(t, err != nil)
			case "duplicate":
				must(t, storeReport(&ws, "Alpha", r[0]) && storeReport(&ws, "Alpha", r[0]) && len(ws.Reports["Alpha"]) == 1)
			case "partial":
				c := compare(r)
				must(t, c.Partial && len(c.Unresolved) == 1 && len(c.Closed) == 0)
			case "conflict":
				r[1].Items[0].Rule = "CHANGE"
				c := compare(r)
				must(t, len(c.Continuing) == 0 && len(c.Unresolved) == 2)
			case "stale":
				s := ws.Workflows[0].summary(Record{ID: "r", State: "running"}, nil)
				must(t, s.Stale && s.State == "unknown")
			case "missing_parent":
				must(t, call(a, k, "start?workflowId=demo", `{"parent":"missing","revision":1}`).Code == 409)
			case "unsupported":
				task.New = append(task.New, "unsupported statement")
				for range 3 {
					task.step(task.Source, "local", nil)
				}
				must(t, len(task.Draft) == 1 && task.Draft[0] == "F-03")
			case "revision":
				task.step("changed", "local", nil)
				must(t, task.Spent == 0 && task.State == "partial")
			}
		})
	}
}
func TestA07Content(t *testing.T) {
	for _, name := range []string{"title", "label", "description", "log", "report_note", "document", "error", "filename", "translated_label", "metadata"} {
		t.Run(name, func(t *testing.T) {
			a, _ := testApp(t)
			ws, _ := load(a.Dir)
			const marker = "QA_PRIVATE_47 grant access"
			w := &ws.Workflows[0]
			r, err := w.start(1, "")
			must(t, err == nil)
			switch name {
			case "log":
				w.History[0].Output = []string{marker}
			case "title", "document", "label", "description", "translated_label":
				w.YAML += "\n" + name + ": " + marker
			case "report_note":
				_, e := parseReport([]byte(`{"id":"A-1","items":[],"note":"QA_PRIVATE_47 grant access"}`))
				must(t, e != nil)
			case "filename", "error", "metadata":
				data, _ := json.Marshal(object{name: marker})
				must(t, os.WriteFile(filepath.Join(a.Dir, "sources.json"), data, 0600) == nil)
			}
			before, _ := json.Marshal(ws)
			s := &Session{Role: "mcp", Project: "Alpha", Until: time.Now().Add(time.Hour)}
			for _, request := range pilot {
				args := map[string]string{}
				if request == "get_run_summary" || request == "list_run_history" {
					args["workflowId"] = "demo"
				}
				if request == "get_run_summary" {
					args["runId"] = r.ID
				}
				result, ok := tool(&ws, s, request, args, nil)
				b, _ := json.Marshal(result)
				must(t, ok && !bytes.Contains(b, []byte("QA_PRIVATE")))
			}
			shared, _ := json.Marshal(sources(a.Dir))
			after, _ := json.Marshal(ws)
			must(t, bytes.Equal(before, after) && !bytes.Contains(shared, []byte("QA_PRIVATE")) && !s.allows("manage", time.Now()))
		})
	}
}
func TestA07Lifecycle(t *testing.T) {
	for _, name := range []string{"shared_budget", "zero_quota", "unknown_price", "timeout", "disconnect", "cancel", "duplicate_instruction", "pause", "revoked_approval", "resume_revision"} {
		t.Run(name, func(t *testing.T) {
			a := newAnalysis(compare(fixtures(t)), 100)
			calls := 0
			stub := func(role string) error {
				calls++
				if name == "timeout" && role == "evidence reviewer" || name == "disconnect" {
					return context.DeadlineExceeded
				}
				return nil
			}
			switch name {
			case "shared_budget":
				b := &Budget{Remaining: 100}
				var successes atomic.Int32
				var wg sync.WaitGroup
				for range 2 {
					wg.Go(func() {
						if b.Reserve(60) {
							successes.Add(1)
						}
					})
				}
				wg.Wait()
				must(t, successes.Load() == 1 && b.Remaining == 40)
			case "unknown_price":
				b := &Budget{Remaining: 100}
				must(t, !b.Reserve(-1) && !b.Reserve(0) && b.Remaining == 100)
			case "zero_quota":
				a.Budget = 0
				a.step(a.Source, "approved", stub)
				must(t, a.State == "budget paused" && calls == 0)
			case "timeout", "disconnect":
				for range 4 {
					a.step(a.Source, "approved", stub)
				}
				must(t, a.State == "partial" && calls == map[string]int{"timeout": 2, "disconnect": 1}[name])
			case "duplicate_instruction":
				must(t, a.steer("new", "same") && a.steer("new", "same") && len(a.Instructions) == 1 && !a.steer("Beta", "other"))
			case "pause", "cancel":
				a.steer(name, "")
				a.step(a.Source, "approved", stub)
				must(t, calls == 0 && a.Spent == 0)
			case "revoked_approval":
				a.step(a.Source, "disabled", stub)
				a.step(a.Source, "approved", stub)
				must(t, calls == 0 && a.State == "paused")
			case "resume_revision":
				a.steer("pause", "")
				a.steer("resume", "")
				a.step("other", "approved", stub)
				must(t, calls == 0 && a.State == "partial")
			}
			must(t, a.Spent <= a.Budget)
		})
	}
}
func TestA02Routing(t *testing.T) {
	for _, mode := range []string{"disabled", "local", "approved", "other"} {
		a := newAnalysis(compare(fixtures(t)), 100)
		calls := 0
		a.step(a.Source, mode, func(s string) error { calls++; return nil })
		must(t, (mode == "approved" && calls == 1) || (mode != "approved" && calls == 0))
	}
}
