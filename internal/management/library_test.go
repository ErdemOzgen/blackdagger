package management

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestOfflineLibrary(t *testing.T) {
	a, k := testApp(t)
	rows, err := templates()
	must(t, err == nil && len(rows) == 30)
	for _, role := range []string{"viewer", "extension", "mcp"} {
		grant := a.session(role)
		must(t, call(a, grant, "library", "").Code == 404 && call(a, grant, "create", "{}").Code == 404)
	}
	must(t, call(a, k, "create", `{"template":"daily-volume","digest":"changed"}`).Code == 409)
	output := call(a, k, "library", "")
	must(t, output.Code == 200 && !strings.Contains(output.Body.String(), `"script":`))
	for _, tpl := range rows {
		res := call(a, k, "create", fmt.Sprintf(`{"template":%q,"digest":%q}`, tpl.ID, tpl.SHA256))
		var out struct{ WorkflowID string }
		must(t, res.Code == 200 && json.Unmarshal(res.Body.Bytes(), &out) == nil)
		doc, e := load(a.Dir)
		wf := doc.find("Alpha", out.WorkflowID)
		must(t, e == nil && wf != nil && wf.YAML == tpl.YAML && len(wf.History) == 0)
		run, e := wf.start(1, "")
		must(t, e == nil)
		if run.State == "waiting" {
			last := wf.History[len(wf.History)-1]
			step := last.Trace[len(last.Trace)-1].Name
			must(t, wf.decideWithActor(&wf.History[len(wf.History)-1], step, "approve", "reviewer", "Approved in test"))
			run = wf.History[len(wf.History)-1]
		}
		must(t, run.State == "succeeded" && len(run.Output) == len(Validate(tpl.YAML).Steps))
	}
	doc, _ := load(a.Dir)
	must(t, len(doc.Workflows) == 31)
}
func TestCalculationLimits(t *testing.T) {
	for _, c := range []struct {
		cmd  string
		data []int
		want int
		code string
	}{
		{"min", nil, 0, "EMPTY_ARRAY"}, {"max", []int{-1, 3}, 3, ""}, {"unique | length", []int{2, 2, 4}, 2, ""},
		{"add", []int{math.MaxInt, 1}, 0, "OVERFLOW"}, {"add", []int{math.MinInt, -1}, 0, "OVERFLOW"}, {"other", []int{1}, 0, "UNSUPPORTED_EXECUTOR"},
	} {
		got, code := calculate(".items | "+c.cmd, c.data)
		must(t, got == c.want && code == c.code)
	}
}
