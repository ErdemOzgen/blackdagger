package management

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestConnectionsScopeAndLifecycle(t *testing.T) {
	a, k := testApp(t)
	now := time.Now()
	a.now = func() time.Time { return now }
	for _, role := range []string{"viewer", "mcp", "extension"} {
		key := a.session(role)
		user := key
		if role == "extension" {
			user = "ext:" + user
		}
		must(t, call(a, user, "connections", "").Code == 404)
		delete(a.Sessions, key)
	}
	must(t, call(a, k, "connections?projectId=Beta", "").Code == 404)
	must(t, call(a, k, "connections", "{}").Code == 404)
	check := func(grants int, pending bool) {
		before := len(a.Sessions)
		r := call(a, k, "connections", "")
		var data struct {
			Schema    int
			ProjectID string
			MCP       struct {
				Tools     []string
				Transport string
			}
			WebKit struct {
				Grants  int
				Pending bool
			}
		}
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &data) != nil {
			t.Fatalf("status %d", r.Code)
		}
		must(t, data.Schema == 2 && data.ProjectID == "Alpha" && data.MCP.Transport == "stdio" && reflect.DeepEqual(data.MCP.Tools, pilot))
		must(t, data.WebKit.Grants == grants && data.WebKit.Pending == pending && before == len(a.Sessions))
		for _, secret := range []string{a.Dir, k, a.Pair, "Beta"} {
			must(t, secret == "" || !strings.Contains(r.Body.String(), secret))
		}
	}
	check(0, false)
	other := a.session("extension")
	a.Sessions[other].Project = "Beta"
	must(t, call(a, k, "code", "{}").Code == 200)
	check(0, true)
	now = now.Add(2 * time.Minute)
	check(0, false)
	must(t, call(a, k, "code", "{}").Code == 200)
	must(t, call(a, "ext:", "pair", `{"code":"`+a.Pair+`"}`).Code == 200)
	check(1, false)
	expired := a.session("extension")
	a.Sessions[expired].Until = now
	check(1, false)
	must(t, call(a, k, "revoke", "{}").Code == 200)
	check(0, false)
	must(t, a.Sessions[other] != nil)
}

func TestConnectionsObservationParity(t *testing.T) {
	a, k := testApp(t)
	ws, err := load(a.Dir)
	must(t, err == nil)
	w := &ws.Workflows[0]
	w.History = []Record{{ID: "r", State: "running", At: time.Now().UTC(), Attempt: 1, Revision: 1}}
	must(t, save(a.Dir, ws) == nil)
	for _, live := range []bool{true, false} {
		at := time.Now()
		if !live {
			at = at.Add(-time.Minute)
		}
		b, _ := json.Marshal(Summary{Project: w.Project, Workflow: w.ID, Run: "r", Observed: at, State: "running"})
		must(t, os.WriteFile(filepath.Join(a.Dir, "observation.json"), b, 0600) == nil)
		var page struct{ Items []Summary }
		check := func(method string) {
			t.Helper()
			if len(page.Items) == 0 || page.Items[0].Stale == live || live && (page.Items[0].State != "running" || page.Items[0].Source != "live") || !live && page.Items[0].State != "unknown" {
				t.Errorf("%s observation disagrees, live=%v", method, live)
			}
			page.Items = nil
		}
		must(t, json.Unmarshal(call(a, k, "workflows", "").Body.Bytes(), &page) == nil)
		check("api")
		var buf bytes.Buffer
		must(t, SummaryCLI(a.Dir, json.NewEncoder(&buf)) == 0 && json.Unmarshal(buf.Bytes(), &page) == nil)
		check("summary")
		buf.Reset()
		req := `{"jsonrpc":"2.0","id":1,"method":"initialize"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_workflows"}}`
		must(t, ServeMCP(a.Dir, strings.NewReader(req), &buf) == 0)
		var reply struct {
			Result struct{ Content []struct{ Text string } }
		}
		d := json.NewDecoder(&buf)
		must(t, d.Decode(&reply) == nil && d.Decode(&reply) == nil && len(reply.Result.Content) == 1 && json.Unmarshal([]byte(reply.Result.Content[0].Text), &page) == nil)
		check("mcp")
	}
}
