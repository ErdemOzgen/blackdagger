package management

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

const sampleActions = `name: review
actions:
  notice.show:
    input_schema:
      type: object
      additionalProperties: false
      required: [text]
      properties:
        text:
          type: string
    template:
      action: log.write
      with:
        message: 'Checked {{ .input.text }}'
steps:
  - name: check
    action: notice.show
    with: {text: summary}
  - name: approve
    depends: [check]
    action: human.task
    with: {message: Release summary}
  - name: finish
    depends: [approve]
    action: noop
`

func TestOperationsFlow(t *testing.T) {
	a, k := testApp(t)
	body, _ := json.Marshal(object{"yaml": sampleActions, "revision": 1})
	change := call(a, k, "save?workflowId=demo", string(body))
	if !strings.Contains(change.Body.String(), "OK") {
		t.Fatal(change.Body.String())
	}
	start := call(a, k, "start?workflowId=demo", `{"revision":2}`)
	var data struct{ Item Summary }
	must(t, json.Unmarshal(start.Body.Bytes(), &data) == nil && data.Item.State == "waiting")
	query := "?workflowId=demo&runId=" + data.Item.Run
	for _, role := range []string{"extension", "viewer", "mcp"} {
		s := a.session(role)
		for _, route := range []string{"inspect" + query, "wiki?workflowId=demo", "reviews", "system"} {
			must(t, call(a, s, route, "").Code == 404)
		}
		must(t, call(a, s, "decision"+query, `{"op":"approve","step":"approve"}`).Code == 404)
	}
	must(t, call(a, k, "start?workflowId=demo", `{"revision":2}`).Code == 409)
	must(t, call(a, k, "decision"+query, `{"op":"approve","step":"approve"}`).Code == 200)
	must(t, call(a, k, "decision"+query, `{"op":"approve","step":"approve"}`).Code == 409)
	details := call(a, k, "inspect"+query, "")
	must(t, details.Code == 200 && strings.Contains(details.Body.String(), "durationNs") && strings.Contains(details.Body.String(), "succeeded"))
	must(t, strings.Contains(call(a, k, "output"+query, "").Body.String(), "Checked summary"))
	must(t, call(a, k, "wiki-save?workflowId=demo", `{"text":"# Runbook","revision":0}`).Code == 200)
	must(t, call(a, k, "wiki-save?workflowId=demo", `{"text":"stale","revision":0}`).Code == 409)
	must(t, strings.Contains(call(a, k, "wiki?workflowId=demo", "").Body.String(), "Runbook"))
}
func TestOperationsRejection(t *testing.T) {
	for _, bad := range []string{"text: 1", "extra: unlisted, text: ok", "other: missing"} {
		must(t, Validate(strings.Replace(sampleActions, "text: summary", bad, 1)).Code != "OK")
	}
	for _, bad := range []string{"exec", "run", "ssh.run", "docker.run", "file.read"} {
		must(t, Validate(strings.Replace(sampleActions, "action: noop", "action: "+bad, 1)).Code != "OK")
	}
}

func TestResumeDeletedState(t *testing.T) {
	w := Workflow{State: map[string]string{"old": "original"}, History: []Record{{ID: "paused"}}}
	w.execute(&w.History[0], []Step{
		{Name: "remove", Action: "state.delete", With: map[string]any{"key": "old"}},
		{Name: "confirm", Action: "human.task", With: map[string]any{"message": "Continue"}},
		{Name: "list", Action: "state.list"},
	})
	b, err := json.Marshal(w)
	var restored Workflow
	if err != nil || json.Unmarshal(b, &restored) != nil || w.State["old"] != "original" {
		t.Fatal("pause changed committed state")
	}
	if !restored.decide(&restored.History[0], "confirm", "approve") || len(restored.State) != 0 {
		t.Fatal("deleted key reappeared after reopening pending record")
	}
}

func TestActionCatalog(t *testing.T) {
	state, files, initial := map[string]string{}, map[string]string{}, map[string]string{"old": "test"}
	cases := []struct{ name, expected string }{
		{"noop", "ok"}, {"log.write", "request"}, {"human.task", "request"}, {"outputs.write", "yes"},
		{"artifact.write", "stored count"}, {"artifact.read", "yes"}, {"artifact.list", "count"},
		{"state.set", "stored count"}, {"state.get", "yes"}, {"state.list", "count"}, {"state.diff", "count, old"}, {"state.delete", "removed count"},
		{"data.pick", "7"}, {"data.convert", `{"count":7,"items":[1,2]}`}, {"jq.filter", "2"}, {"template.render", "N=7"},
	}
	values := map[string]string{"message": "request", "key": "count", "value": "yes", "text": "N={{ .input.count }}", "json": `{"items":[1,2], "count":7}`, "expression": ".items | length"}
	seen := map[string]bool{}
	for _, tc := range cases {
		s := Step{Action: tc.name, With: map[string]any{}}
		for _, field := range actionFields[s.Action] {
			s.With[field] = values[field]
		}
		if !compileAction(&s, nil) {
			t.Fatal(s.Action)
		}
		got, code := runAction(s, state, initial, files)
		if code != "" || got != tc.expected {
			t.Fatalf("%s: %q %s", s.Action, got, code)
		}
		seen[s.Action] = true
	}
	if len(seen) != len(actionFields) {
		t.Fatal("missing action case")
	}
}

func TestHistoryPaginationBeyond100(t *testing.T) {
	a, k := testApp(t)
	ws, err := load(a.Dir)
	must(t, err == nil)
	now := time.Now().UTC()
	ws.Workflows[0].History = nil
	for i := 1; i <= 105; i++ {
		state := "succeeded"
		if i == 105 {
			state = "failed"
		}
		ws.Workflows[0].History = append(ws.Workflows[0].History, Record{
			ID:       fmt.Sprintf("RUN-%03d", i),
			Attempt:  i,
			Revision: 1,
			State:    state,
			At:       now.Add(time.Duration(i) * time.Second),
		})
	}
	must(t, save(a.Dir, ws) == nil)
	var p1, p2 Page
	r1 := call(a, k, "history?workflowId=demo&limit=100", "")
	must(t, r1.Code == 200 && json.Unmarshal(r1.Body.Bytes(), &p1) == nil)
	must(t, len(p1.Items) == 100 && p1.Next != "" && p1.Counts["succeeded"] == 104 && p1.Counts["failed"] == 1)
	r2 := call(a, k, "history?workflowId=demo&limit=100&cursor="+p1.Next, "")
	must(t, r2.Code == 200 && json.Unmarshal(r2.Body.Bytes(), &p2) == nil)
	must(t, len(p2.Items) == 5 && p2.Next == "")
	seen := map[string]bool{}
	for _, it := range append(p1.Items, p2.Items...) {
		seen[it.Run] = true
	}
	must(t, len(seen) == 105)
}

func TestMaskedOutputSearchAndStepFilter(t *testing.T) {
	a, k := testApp(t)
	ws, _ := load(a.Dir)
	w := &ws.Workflows[0]
	r, err := w.start(1, "")
	must(t, err == nil)
	lines := make([]string, 250)
	for i := range lines {
		lines[i] = fmt.Sprintf("step_%d = line %d", i, i)
	}
	lines[180] = "secret_step = token=super-secret-value QA_PRIVATE_47"
	lines[220] = "finish = ok-marker-220"
	w.History[0].Output = lines
	must(t, save(a.Dir, ws) == nil)

	// Secret oracle protection: searching masked secret values returns zero matches.
	for _, probe := range []string{"super-secret-value", "QA_PRIVATE_47"} {
		rec := call(a, k, "output?workflowId=demo&runId="+r.ID+"&q="+probe, "")
		var out struct {
			Lines        []string
			MatchedTotal int
		}
		must(t, rec.Code == 200 && json.Unmarshal(rec.Body.Bytes(), &out) == nil && out.MatchedTotal == 0 && len(out.Lines) == 0)
	}
	// Searching across pages for public marker succeeds.
	rec := call(a, k, "output?workflowId=demo&runId="+r.ID+"&q=ok-marker-220", "")
	var out struct {
		Lines        []string
		Total        int
		MatchedTotal int
		HasPrev      bool
		HasNext      bool
	}
	must(t, rec.Code == 200 && json.Unmarshal(rec.Body.Bytes(), &out) == nil && out.Total == 250 && out.MatchedTotal == 1 && len(out.Lines) == 1 && out.Lines[0] == "finish = ok-marker-220")

	// Cross-page step selection finds line 220 directly.
	stepRec := call(a, k, "output?workflowId=demo&runId="+r.ID+"&step=finish", "")
	must(t, stepRec.Code == 200 && strings.Contains(stepRec.Body.String(), "finish = ok-marker-220"))

	// Offset pagination reports hasPrev/hasNext accurately.
	page2 := call(a, k, "output?workflowId=demo&runId="+r.ID+"&offset=100", "")
	must(t, page2.Code == 200 && json.Unmarshal(page2.Body.Bytes(), &out) == nil && out.HasPrev && out.HasNext && len(out.Lines) == 100)
}

func TestWorkflowVersionHistoryAndRetryLineage(t *testing.T) {
	a, k := testApp(t)
	ws, _ := load(a.Dir)
	orig := ws.Workflows[0].YAML
	v2 := strings.Replace(orig, "name: demo", "name: demo-v2", 1)
	b2, _ := json.Marshal(object{"yaml": v2, "revision": 1})
	must(t, call(a, k, "save?workflowId=demo", string(b2)).Code == 200)
	v3 := strings.Replace(v2, "name: demo-v2", "name: demo-v3", 1)
	b3, _ := json.Marshal(object{"yaml": v3, "revision": 2})
	must(t, call(a, k, "save?workflowId=demo", string(b3)).Code == 200)

	defRec := call(a, k, "definition?workflowId=demo", "")
	var def struct {
		Revision  int
		Revisions []WorkflowRevision
	}
	must(t, defRec.Code == 200 && json.Unmarshal(defRec.Body.Bytes(), &def) == nil && def.Revision == 3 && len(def.Revisions) == 3)
	must(t, def.Revisions[0].Revision == 1 && def.Revisions[0].YAML == orig && def.Revisions[2].Revision == 3)

	// Retry lineage exposes childRunIds forward and parentRunId backward.
	ws, _ = load(a.Dir)
	ws.Workflows[0].History = []Record{
		{ID: "failed-1", Attempt: 1, Revision: 3, State: "failed", At: time.Now().UTC()},
	}
	must(t, save(a.Dir, ws) == nil)
	retryRec := call(a, k, "start?workflowId=demo", `{"revision":3,"parent":"failed-1"}`)
	var started struct{ Item Summary }
	must(t, retryRec.Code == 200 && json.Unmarshal(retryRec.Body.Bytes(), &started) == nil && started.Item.Parent == "failed-1")
	parentRec := call(a, k, "run?workflowId=demo&runId=failed-1", "")
	must(t, parentRec.Code == 200 && strings.Contains(parentRec.Body.String(), started.Item.Run) && strings.Contains(parentRec.Body.String(), `"totalAttempts":2`))
}

func TestHumanApprovalMetadata(t *testing.T) {
	a, k := testApp(t)
	body, _ := json.Marshal(object{"yaml": sampleActions, "revision": 1})
	must(t, call(a, k, "save?workflowId=demo", string(body)).Code == 200)
	start := call(a, k, "start?workflowId=demo", `{"revision":2}`)
	var data struct{ Item Summary }
	must(t, start.Code == 200 && json.Unmarshal(start.Body.Bytes(), &data) == nil && data.Item.State == "waiting")
	q := "?workflowId=demo&runId=" + data.Item.Run
	decBody, _ := json.Marshal(object{"op": "approve", "step": "approve", "note": "Reviewed ok QA_PRIVATE_47"})
	must(t, call(a, k, "decision"+q, string(decBody)).Code == 200)
	insp := call(a, k, "inspect"+q, "")
	must(t, insp.Code == 200 && strings.Contains(insp.Body.String(), `"decision":"approved"`) && strings.Contains(insp.Body.String(), `[masked]`) && !strings.Contains(insp.Body.String(), "QA_PRIVATE_47"))
}

func TestProjectWikiPagesAndFolders(t *testing.T) {
	a, k := testApp(t)
	create := call(a, k, "wiki-page-save", `{"folder":"operations/incident","title":"Recovery Guide","text":"# Recovery\nCheck logs first.","revision":0}`)
	var saved struct {
		Meta struct{ ID, Folder, Title string }
		Page WikiRevision
	}
	must(t, create.Code == 200 && json.Unmarshal(create.Body.Bytes(), &saved) == nil && saved.Meta.ID != "" && saved.Page.Revision == 1)
	list := call(a, k, "wiki-pages", "")
	must(t, list.Code == 200 && strings.Contains(list.Body.String(), "Recovery Guide") && strings.Contains(list.Body.String(), "operations/incident"))
	read := call(a, k, "wiki-page?pageId="+saved.Meta.ID, "")
	must(t, read.Code == 200 && strings.Contains(read.Body.String(), "Check logs first."))
	// Stale revision rejected with 409.
	stale := call(a, k, "wiki-page-save", fmt.Sprintf(`{"pageId":%q,"folder":"operations/incident","title":"Recovery Guide","text":"Updated","revision":0}`, saved.Meta.ID))
	must(t, stale.Code == 409)
	// Valid update increments revision.
	upd := call(a, k, "wiki-page-save", fmt.Sprintf(`{"pageId":%q,"folder":"operations/incident","title":"Recovery Guide","text":"# Recovery v2\nUpdated.","revision":1}`, saved.Meta.ID))
	must(t, upd.Code == 200 && strings.Contains(upd.Body.String(), `"revision":2`))
	// Unsafe folder and sensitive marker rejected.
	must(t, call(a, k, "wiki-page-save", `{"folder":"../escape","title":"Bad","text":"Hello","revision":0}`).Code == 400)
	must(t, call(a, k, "wiki-page-save", `{"folder":"ops","title":"Secret","text":"QA_PRIVATE_47","revision":0}`).Code == 400)
	// Non-manage roles denied.
	for _, role := range []string{"viewer", "extension", "mcp"} {
		sk := a.session(role)
		must(t, call(a, sk, "wiki-pages", "").Code == 404)
		must(t, call(a, sk, "wiki-page?pageId="+saved.Meta.ID, "").Code == 404)
	}
}
