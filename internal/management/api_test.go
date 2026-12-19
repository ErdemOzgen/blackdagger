package management

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func testApp(t *testing.T) (*App, string) {
	t.Helper()
	dir := t.TempDir()
	if _, e := Open(dir); e != nil {
		t.Fatal(e)
	}
	a := New(dir, "127.0.0.1:8000", "/local/")
	return a, a.session("maintainer")
}
func call(a *App, k, path, body string) *httptest.ResponseRecorder {
	method := "GET"
	if body != "" {
		method = "POST"
	}
	r := httptest.NewRequest(method, "http://"+a.Host+a.Base+"api/v2/"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "http://"+a.Host)
	if strings.HasPrefix(k, "ext:") {
		r.Header.Set("Origin", "chrome-extension://demo")
		r.Header.Set("Authorization", "Bearer "+k[4:])
	} else {
		r.AddCookie(&http.Cookie{Name: "bd", Value: k})
	}
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, r)
	return rec
}
func must(t *testing.T, ok bool) {
	t.Helper()
	if !ok {
		t.Fatal("unexpected result")
	}
}
func TestK13Audit(t *testing.T) {
	a, _ := testApp(t)
	for _, role := range []string{"maintainer", "extension", "viewer", "mcp"} {
		k := a.session(role)
		for _, r := range []struct {
			path, body string
			ok         bool
		}{{"workflows", "", true}, {"console", `{"op":"health"}`, role == "maintainer"}, {"raw", "", false}, {"policy", `{}`, false}} {
			got := call(a, k, r.path, r.body)
			must(t, (got.Code == 200) == r.ok)
		}
	}
	data, e := os.ReadFile(filepath.Join(a.Dir, "audit.jsonl"))
	must(t, e == nil && bytes.Count(data, []byte("\n")) == 16 && !bytes.Contains(data, []byte("health")))
}
func TestK01K02K05K11(t *testing.T) {
	a, k := testApp(t)
	ws, _ := load(a.Dir)
	wf := ws.Workflows[0]
	ws.Workflows = nil
	now := time.Now().UTC()
	for i := 1; i <= 102; i++ {
		w := wf
		w.ID = fmt.Sprintf("WF-%03d", i)
		if i == 102 {
			w.Project = "Beta"
		}
		r := Record{ID: fmt.Sprintf("R%d", i), State: "succeeded", At: now, Revision: 1, Attempt: 1, Output: []string{"QA_PRIVATE_47"}}
		if i == 100 {
			r.State = "running"
		}
		if i == 101 {
			r.State = "failed"
		}
		w.History = []Record{r}
		ws.Workflows = append(ws.Workflows, w)
	}
	ws.Workflows[0].History = nil
	parent := ""
	for i := 1; i <= 31; i++ {
		r, err := ws.Workflows[0].start(1, parent)
		must(t, err == nil && r.Parent == parent && r.ID != parent && r.Attempt == i)
		parent = r.ID
	}
	must(t, save(a.Dir, ws) == nil)
	var p Page
	read := func(path string) {
		p = Page{}
		rec := call(a, k, path, "")
		must(t, rec.Code == 200 && json.Unmarshal(rec.Body.Bytes(), &p) == nil && !strings.Contains(rec.Body.String(), "Beta") && !strings.Contains(rec.Body.String(), "QA_PRIVATE") && !strings.Contains(rec.Body.String(), "script"))
	}
	read("workflows?limit=100")
	must(t, len(p.Items) == 100 && p.Next != "" && p.Counts["succeeded"] == 99 && p.Counts["unknown"] == 1 && p.Counts["failed"] == 1)
	s := p.Items[99]
	must(t, s.State == "unknown" && s.Last == "running" && s.Stale)
	read("workflows?cursor=" + p.Next)
	must(t, len(p.Items) == 1 && p.Items[0].Workflow == "WF-101")
	read("history?workflowId=WF-001")
	must(t, len(p.Items) == 31 && p.Items[0].Parent == p.Items[1].Run)
	a.Live = func(_, _, _ string) (string, bool) { return "running", true }
	read("workflows?state=running")
	must(t, len(p.Items) == 1 && !p.Items[0].Stale)
	for _, q := range []string{"limit=0", "limit=101", "cursor=bad"} {
		must(t, call(a, k, "workflows?"+q, "").Code == 400)
	}
	a1 := call(a, k, "history?workflowId=WF-102", "")
	b := call(a, k, "history?workflowId=absent", "")
	must(t, a1.Code == 404 && b.Code == 404 && a1.Body.String() == b.Body.String())
	after, _ := load(a.Dir)
	must(t, reflect.DeepEqual(ws, after))
	ws.Workflows[1].History[0].State = "corrupt"
	must(t, save(a.Dir, ws) == nil)
	read("workflows")
	must(t, p.Partial)
}
func TestK07U01U04(t *testing.T) {
	a, k := testApp(t)
	ws, _ := load(a.Dir)
	text := ws.Workflows[0].YAML
	cycle, err := os.ReadFile("testdata/cycle.yaml")
	must(t, err == nil && Validate(string(cycle)).Code == "CYCLE")
	must(t, Validate(strings.ReplaceAll(text, "executor: jq", "executor: shell")).Code == "UNSUPPORTED_EXECUTOR")
	saveYAML := func(text string, rev int) *httptest.ResponseRecorder {
		b, _ := json.Marshal(object{"yaml": text, "revision": rev})
		return call(a, k, "save?workflowId=demo", string(b))
	}
	rev := func() string { b, _ := os.ReadFile(filepath.Join(a.Dir, "workspace.json")); return string(b) }
	prev := rev()
	must(t, saveYAML(string(cycle), 1).Code == 200 && prev == rev())
	must(t, saveYAML(text, 1).Code == 200 && saveYAML(text, 1).Code == 409)
	must(t, call(a, k, "start?workflowId=demo", `{"revision":2}`).Code == 200)
	ws, _ = load(a.Dir)
	must(t, reflect.DeepEqual(ws.Workflows[0].History[0].Output, []string{"count = 3", "total = 6"}))
	os.Mkdir(filepath.Join(a.Dir, "nested"), 0700)
	os.WriteFile(filepath.Join(a.Dir, "nested", "a.yaml"), []byte(text), 0600)
	for name, want := range map[string]string{"nested/a.yaml": "OK", "../other": "IMPORT", "root.yaml": "IMPORT"} {
		must(t, os.WriteFile(filepath.Join(a.Dir, "root.yaml"), []byte("name: root\nimports: ["+name+"]"), 0600) == nil)
		must(t, ValidateFile(a.Dir, "root.yaml").Code == want)
	}
}
func TestT02T03(t *testing.T) {
	a, k := testApp(t)
	now := time.Now()
	a.now = func() time.Time { return now }
	c := func(op string) *httptest.ResponseRecorder { return call(a, k, "console", `{"op":"`+op+`"}`) }
	must(t, c("health").Code == 200 && c("version").Code == 200 && c("free text").Code == 404)
	must(t, call(a, k, "console?projectId=Beta", `{"op":"version"}`).Code == 404)
	for range 201 {
		must(t, c("help").Code == 200)
	}
	must(t, len(a.Sessions[k].Lines) == 200)
	now = now.Add(5 * time.Minute)
	must(t, c("help").Code == 404)
	k = a.session("maintainer")
	for range 10 {
		must(t, c("help").Code == 200)
		now = now.Add(3 * time.Minute)
	}
	must(t, c("help").Code == 404)
	k = a.session("maintainer")
	delete(a.Sessions, k)
	must(t, c("health").Code == 404)
	b, _ := os.ReadFile(filepath.Join(a.Dir, "audit.jsonl"))
	must(t, !bytes.Contains(b, []byte("free text")) && !bytes.Contains(b, []byte("API ready")))
}
func TestB03Pair(t *testing.T) {
	a, k := testApp(t)
	code := func() string { must(t, call(a, k, "code", "{}").Code == 200); return `{"code":"` + a.Pair + `"}` }
	req := code()
	a.Expires = time.Now().Add(-time.Second)
	must(t, call(a, "ext:", "pair", req).Code == 403)
	req = code()
	r := call(a, "ext:", "pair", req)
	var resp struct{ Token string }
	must(t, r.Code == 200 && json.Unmarshal(r.Body.Bytes(), &resp) == nil && call(a, "ext:", "pair", req).Code == 403)
	x := "ext:" + resp.Token
	must(t, call(a, x, "workflows", "").Code == 200 && call(a, x, "console", `{"op":"health"}`).Code == 404)
	must(t, call(a, k, "revoke", "{}").Code == 200 && call(a, x, "workflows", "").Code == 404)
}
func TestW03Embedded(t *testing.T) {
	a, _ := testApp(t)
	data, _ := assets.ReadFile("web/manifest.json")
	var files []string
	must(t, json.Unmarshal(data, &files) == nil && len(files) >= 8)
	all, _ := fs.ReadDir(assets, "web")
	must(t, len(all) == len(files)+1)
	for _, name := range append(files, "manifest.json") {
		b, e := assets.ReadFile("web/" + name)
		must(t, e == nil && len(b) > 0)
		if name == "index.html" {
			name = ""
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", "http://"+a.Host+a.Base+name, nil))
		must(t, w.Code == 200 && bytes.Equal(b, w.Body.Bytes()))
	}
}
func TestC01Inventory(t *testing.T) {
	a, _ := testApp(t)
	file := []byte("local metadata")
	os.WriteFile(filepath.Join(a.Dir, "item"), file, 0600)
	c := component{Name: "test", Version: "1", Platform: runtime.GOOS + "/" + runtime.GOARCH, Source: "local", File: "item", SHA256: fmt.Sprintf("%x", sha256.Sum256(file))}
	rows := []component{c, c, c, c}
	rows[1].File = "missing"
	rows[2].Platform = "other"
	rows[3].SHA256 = ""
	b, _ := json.Marshal(object{"schema": 1, "components": rows})
	os.WriteFile(filepath.Join(a.Dir, "inventory.json"), b, 0600)
	items := inventory(a.Dir)
	must(t, len(items) == 4)
	for i, want := range []string{"verified", "missing", "incompatible", "unknown"} {
		must(t, items[i].State == want && items[i].Reason != "")
	}
}
func TestU02(t *testing.T) {
	a, k := testApp(t)
	ws, _ := load(a.Dir)
	w := &ws.Workflows[0]
	r, _ := w.start(1, "")
	w.History[0].Output = make([]string, 10000)
	w.History[0].Output[500] = "secret=QA_PRIVATE_47"
	save(a.Dir, ws)
	rec := call(a, k, "output?workflowId=demo&runId="+r.ID+"&offset=500", "")
	var result struct{ Lines []string }
	must(t, rec.Code == 200 && json.Unmarshal(rec.Body.Bytes(), &result) == nil && len(result.Lines) == 100 && result.Lines[0] == "[masked]")
}
