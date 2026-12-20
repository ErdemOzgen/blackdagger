package management

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHTTPMCPBoundary(t *testing.T) {
	a, k := testApp(t)
	token := id() + id()
	request := func(method, auth, origin, name string, args object) *httptest.ResponseRecorder {
		data, _ := json.Marshal(object{"jsonrpc": "2.0", "id": 1, "method": method, "params": object{"name": name, "arguments": args}})
		r := httptest.NewRequest("POST", "http://"+a.Host+a.Base+"mcp", strings.NewReader(string(data)))
		r.Header.Set("Authorization", "Bearer "+auth)
		r.Header.Set("Content-Type", "application/json")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		rr := httptest.NewRecorder()
		a.ServeHTTP(rr, r)
		return rr
	}
	must(t, request("tools/list", token, "", "", nil).Code == 404)
	a.MCPKey = token
	must(t, request("initialize", "bad", "", "", nil).Code == 401)
	must(t, request("tools/list", token, "chrome-extension://demo", "", nil).Code == 403)
	must(t, request("tools/list", token, "http://"+a.Host, "", nil).Code == 403)
	must(t, request("tools/list", a.session("extension"), "", "", nil).Code == 401)
	must(t, request("initialize", token, "", "", nil).Code == 200)
	invoke := func(name string, args object) string {
		return request("tools/call", token, "", name, args).Body.String()
	}
	for _, name := range []string{"apply_change", "preview_change", "control_run", "terminal", "run", "get_secret"} {
		must(t, strings.Contains(invoke(name, object{}), "-32601"))
	}
	must(t, !strings.Contains(invoke("get_workflow_steps", object{"workflowId": "demo"}), "script"))
	must(t, strings.Contains(invoke("get_run_steps", object{"workflowId": "other", "runId": "x"}), `"isError":true`))
	a.MCPReview = true
	must(t, request("tools/list", token, "", "", nil).Code == 404)
	a.Password = id() + id()
	now := time.Now()
	a.now = func() time.Time { return now }
	browser := func(path, method, payload string) int {
		r := httptest.NewRequest(method, "http://"+a.Host+a.Base+"api/v2/"+path, strings.NewReader(payload))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://"+a.Host)
		r.SetBasicAuth("local", a.Password)
		r.Header.Set("Cookie", "bd="+k)
		rr := httptest.NewRecorder()
		a.ServeHTTP(rr, r)
		return rr.Code
	}
	propose := func(tool string, args object) string {
		var rpc struct {
			Result struct{ Content []struct{ Text string } }
		}
		var data struct{ ReviewID string }
		must(t, json.Unmarshal([]byte(invoke(tool, args)), &rpc) == nil && len(rpc.Result.Content) == 1 && json.Unmarshal([]byte(rpc.Result.Content[0].Text), &data) == nil && data.ReviewID != "")
		return data.ReviewID
	}
	verify := func(key string) bool {
		return strings.Contains(invoke("apply_change", object{"reviewId": key}), `"isError":false`)
	}
	approve := func(key string) { must(t, browser("review", "POST", `{"op":"approve","reviewId":"`+key+`"}`) == 200) }
	change := object{"workflowId": "demo", "revision": 0, "target": "wiki", "text": "# Operational procedure"}
	key := propose("preview_change", change)
	must(t, !verify(key))
	approve(key)
	now = now.Add(6 * time.Minute)
	must(t, !verify(key))
	first := propose("preview_change", change)
	second := propose("preview_change", change)
	approve(first)
	approve(second)
	must(t, verify(first) && !verify(first) && !verify(second))
	must(t, strings.Contains(invoke("get_wiki", object{"workflowId": "demo"}), "Operational procedure"))
	wf := propose("preview_change", object{"workflowId": "demo", "revision": 1, "target": "workflow", "text": sampleActions})
	approve(wf)
	must(t, verify(wf))
	start := propose("control_run", object{"workflowId": "demo", "revision": 2, "op": "start"})
	approve(start)
	must(t, verify(start))
	ws, e := load(a.Dir)
	must(t, e == nil && ws.Workflows[0].waiting())
	stop := propose("control_run", object{"workflowId": "demo", "revision": 2, "op": "stop", "runId": ws.Workflows[0].latest().ID})
	approve(stop)
	must(t, verify(stop))
	ws, e = load(a.Dir)
	must(t, e == nil && ws.Workflows[0].latest().State == "cancelled")
	audit, err := os.ReadFile(filepath.Join(a.Dir, "audit.jsonl"))
	must(t, err == nil && !strings.Contains(string(audit), token) && !strings.Contains(string(audit), "Operational procedure"))
}
func TestStateAndArtifacts(t *testing.T) {
	text := `name: store
steps:
  - name: first
    action: state.set
    with: {key: count, value: '42'}
  - name: next
    action: state.diff
  - name: record
    action: artifact.write
    with: {key: result, value: 'done'}
  - name: finish
    action: artifact.read
    with: {key: result}`
	w := Workflow{YAML: text, Revision: 1}
	r, e := w.start(1, "")
	must(t, e == nil && r.State == "succeeded" && w.State["count"] == "42" && r.Output[1] == "next = count" && r.Output[3] == "finish = done")
	w.Revision++
	w.YAML = strings.Replace(strings.Replace(text, "'42'", "'43'", 1), "{key: result}", "{key: absent}", 1)
	r, e = w.start(2, "")
	must(t, e == nil && r.State == "failed" && r.Trace[3].Error == "NOT_FOUND" && w.State["count"] == "42" && w.History[0].Snapshot == text)
}

func TestHTTPMCPScopedToolsAndAdminIsolation(t *testing.T) {
	a, k := testApp(t)
	token := id() + id()
	a.MCPKey = token
	a.Password = id() + id()
	a.AdminUser = "admin"
	a.AdminPassword = id() + id()
	a.SystemTerminal = true

	// Seed two reports and a project wiki page for scoped read tests.
	ws, _ := load(a.Dir)
	storeReport(&ws, "Alpha", Report{ID: "B-01", Items: []Finding{{ID: "F-01", Rule: "R1", Location: "a"}, {ID: "F-02", Rule: "R2", Location: "b"}}})
	storeReport(&ws, "Alpha", Report{ID: "C-01", Partial: true, Items: []Finding{{ID: "F-02", Rule: "R2", Location: "b"}, {ID: "F-03", Rule: "R3", Location: "c"}}})
	page, errCode := ws.saveWikiPage("Alpha", "", "operations", "Triage Runbook", "# Triage\nCheck reports.", 0, time.Now(), "admin")
	must(t, errCode == "" && page != nil)
	must(t, save(a.Dir, ws) == nil)

	rpc := func(method, proto, name string, args object) *httptest.ResponseRecorder {
		params := object{}
		if method == "initialize" {
			params["protocolVersion"] = proto
		}
		if name != "" {
			params["name"] = name
			params["arguments"] = args
		}
		data, _ := json.Marshal(object{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
		r := httptest.NewRequest("POST", "http://"+a.Host+a.Base+"mcp", strings.NewReader(string(data)))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		if proto != "" {
			r.Header.Set("MCP-Protocol-Version", proto)
		}
		rr := httptest.NewRecorder()
		a.ServeHTTP(rr, r)
		return rr
	}

	// Protocol version 2024-11-05 accepted for broader standards-compliant client compatibility.
	init2024 := rpc("initialize", "2024-11-05", "", nil)
	must(t, init2024.Code == 200 && strings.Contains(init2024.Body.String(), `"2024-11-05"`))

	// Without explicit scopes, scoped tools are hidden and denied.
	for _, toolName := range []string{"compare_reports", "get_tool_inventory", "list_wiki_pages", "get_wiki_page", "validate_workflow"} {
		must(t, strings.Contains(rpc("tools/call", "2025-11-25", toolName, object{}).Body.String(), "-32601"))
	}

	// Enable explicit read scopes individually and verify results.
	a.MCPEvidence = true
	a.MCPInventory = true
	a.MCPDocs = true
	list := rpc("tools/list", "2025-11-25", "", nil).Body.String()
	for _, toolName := range []string{"compare_reports", "get_tool_inventory", "list_wiki_pages", "get_wiki_page", "validate_workflow"} {
		must(t, strings.Contains(list, `"`+toolName+`"`))
	}
	ev := rpc("tools/call", "2025-11-25", "compare_reports", object{}).Body.String()
	must(t, strings.Contains(ev, `"isError":false`) && strings.Contains(ev, "F-03") && strings.Contains(ev, "F-01"))
	inv := rpc("tools/call", "2025-11-25", "get_tool_inventory", object{}).Body.String()
	must(t, strings.Contains(inv, `"isError":false`) && strings.Contains(inv, "Blackcart"))
	pages := rpc("tools/call", "2025-11-25", "list_wiki_pages", object{}).Body.String()
	must(t, strings.Contains(pages, `"isError":false`) && strings.Contains(pages, page.ID))
	onePage := rpc("tools/call", "2025-11-25", "get_wiki_page", object{"pageId": page.ID}).Body.String()
	must(t, strings.Contains(onePage, `"isError":false`) && strings.Contains(onePage, "Check reports."))
	valOK := rpc("tools/call", "2025-11-25", "validate_workflow", object{"yaml": sampleActions}).Body.String()
	must(t, strings.Contains(valOK, `"isError":false`) && strings.Contains(valOK, `\"code\":\"OK\"`))

	// Strict AI-vs-Admin separation: MCP bearer key is refused on ALL privileged browser/admin routes.
	for _, route := range []string{"system-terminal", "admin/sessions", "admin/audit", "console", "output?workflowId=demo&runId=x", "reviews"} {
		r := httptest.NewRequest("GET", "http://"+a.Host+a.Base+"api/v2/"+route, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Accept", "text/event-stream")
		rr := httptest.NewRecorder()
		a.ServeHTTP(rr, r)
		must(t, rr.Code == 404 || rr.Code == 401 || rr.Code == 403)
	}
	_ = k
}

func TestStdioMCPInteropAndScopes(t *testing.T) {
	a, _ := testApp(t)
	ws, _ := load(a.Dir)
	storeReport(&ws, "Alpha", Report{ID: "B-01", Items: []Finding{{ID: "F-01", Rule: "R1", Location: "a"}}})
	storeReport(&ws, "Alpha", Report{ID: "C-01", Items: []Finding{{ID: "F-02", Rule: "R2", Location: "b"}}})
	must(t, save(a.Dir, ws) == nil)

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"compare_reports","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_tool_inventory","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_health","arguments":{"projectId":123}}}`,
	}, "\n") + "\n"
	var out strings.Builder
	must(t, ServeMCPWithScopes(a.Dir, strings.NewReader(input), &out, true, true) == 0)
	text := out.String()
	must(t, strings.Contains(text, `"2024-11-05"`) && strings.Contains(text, "compare_reports") && strings.Contains(text, "get_tool_inventory") && strings.Contains(text, "F-02") && strings.Contains(text, "-32601"))
}
