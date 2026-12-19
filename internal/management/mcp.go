package management

import (
	"bufio"
	"encoding/json"
	"io"
	"slices"
	"time"
)

var pilot = []string{"get_health", "list_workflows", "get_run_summary", "list_run_history"}

var toolDescriptions = map[string]string{
	"get_health":         "Check whether the local BlackDagger workspace is readable.",
	"list_workflows":     "List authorized workflow IDs and last observations. Follow next using cursor.",
	"list_run_history":   "List attempts for one workflow ID. Follow next using cursor.",
	"get_run_summary":    "Read one observed run by workflow ID and run ID. Unknown or stale is not a failure.",
	"compare_reports":    "Read sanitized evidence comparison counts and finding IDs for the authorized project (requires evidence scope).",
	"get_tool_inventory": "Read verified, missing, incompatible and unknown local package inventory entries (requires inventory scope).",
}

var toolTitles = map[string]string{
	"get_health":         "Workspace Health",
	"list_workflows":     "List Workflows",
	"list_run_history":   "List Run History",
	"get_run_summary":    "Get Run Summary",
	"compare_reports":    "Compare Reports",
	"get_tool_inventory": "Get Tool Inventory",
}

func toolDefinition(name string) object {
	props := object{"projectId": object{"type": "string", "description": "Optional. Only the local Alpha project is available."}}
	required := []string{}
	if name == "list_workflows" || name == "list_run_history" {
		props["cursor"] = object{"type": "string"}
	}
	if name == "list_run_history" || name == "get_run_summary" {
		required = append(required, "workflowId")
	}
	if name == "get_run_summary" {
		required = append(required, "runId")
	}
	for _, key := range required {
		props[key] = object{"type": "string", "minLength": 1}
	}
	return object{
		"name":        name,
		"title":       toolTitles[name],
		"description": toolDescriptions[name],
		"annotations": object{
			"readOnlyHint":    true,
			"destructiveHint": false,
			"idempotentHint":  true,
			"openWorldHint":   false,
		},
		"inputSchema": object{
			"type":                 "object",
			"properties":           props,
			"required":             required,
			"additionalProperties": false,
		},
	}
}

func SummaryCLI(dir string, out *json.Encoder) int {
	ws, err := load(dir)
	if err != nil {
		return 2
	}
	items, partial := ws.list("Alpha", "", localObservation(dir))
	out.Encode(object{"items": items, "partial": partial, "schema": 2})
	return 0
}

func tool(ws *Workspace, s *Session, name string, args map[string]string, live Live) (any, bool) {
	if !s.allows("summary", time.Now()) || s.Role != "mcp" {
		return nil, false
	}
	if !slices.Contains(pilot, name) {
		return nil, false
	}
	schema := toolDefinition(name)["inputSchema"].(object)
	for _, k := range schema["required"].([]string) {
		if args[k] == "" {
			return nil, false
		}
	}
	for k := range args {
		if _, ok := schema["properties"].(object)[k]; !ok {
			return nil, false
		}
	}
	if project := args["projectId"]; project != "" && project != s.Project {
		return nil, false
	}
	key := args["workflowId"]
	switch name {
	case "get_health":
		return object{"ready": true, "version": Version}, true
	case "list_workflows":
		key = ""
	case "get_run_summary", "list_run_history":
		if key == "" || ws.find(s.Project, key) == nil {
			return nil, false
		}
	default:
		return nil, false
	}
	rows, p := ws.list(s.Project, key, live)
	if name == "get_run_summary" {
		for _, row := range rows {
			if row.Run == args["runId"] {
				return row, true
			}
		}
		return nil, false
	}
	result, e := page(rows, p, "100", args["cursor"], "")
	return result, e == nil
}

func scopedTool(dir string, ws *Workspace, s *Session, name string, args map[string]string, evidence, inv bool) (any, bool) {
	if !s.allows("summary", time.Now()) || s.Role != "mcp" {
		return nil, false
	}
	for k := range args {
		if k != "projectId" {
			return nil, false
		}
	}
	if project := args["projectId"]; project != "" && project != s.Project {
		return nil, false
	}
	switch name {
	case "compare_reports":
		if !evidence {
			return nil, false
		}
		return compare(ws.Reports[s.Project]), true
	case "get_tool_inventory":
		if !inv {
			return nil, false
		}
		items := inventory(dir)
		safe := make([]object, 0, len(items))
		for _, it := range items {
			safe = append(safe, object{
				"name":     it.Name,
				"version":  it.Version,
				"platform": it.Platform,
				"source":   it.Source,
				"state":    it.State,
				"reason":   it.Reason,
			})
		}
		return object{"items": safe}, true
	}
	return nil, false
}

func plainStringArgs(raw map[string]any) (map[string]string, bool) {
	out := map[string]string{}
	for k, v := range raw {
		s, ok := v.(string)
		if !ok {
			return nil, false
		}
		out[k] = s
	}
	return out, true
}

func ServeMCP(dir string, in io.Reader, out io.Writer) int {
	return ServeMCPWithScopes(dir, in, out, false, false)
}

func ServeMCPWithScopes(dir string, in io.Reader, out io.Writer, evidenceScope, inventoryScope bool) int {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), MaxBytes)
	encoder := json.NewEncoder(out)
	s := &Session{Project: "Alpha", Role: "mcp", Until: time.Now().Add(time.Hour)}
	ready := false
	for scanner.Scan() {
		var req struct {
			JSONRPC string
			ID      json.RawMessage
			Method  string
			Params  struct {
				ProtocolVersion string
				Name            string
				Arguments       map[string]any
			}
		}
		if json.Unmarshal(scanner.Bytes(), &req) != nil || req.JSONRPC != "2.0" {
			encoder.Encode(object{"jsonrpc": "2.0", "id": nil, "error": object{"code": -32600, "message": "Invalid request"}})
			continue
		}
		if len(req.ID) == 0 {
			continue
		}
		reply := object{"jsonrpc": "2.0", "id": req.ID}
		var result any
		switch req.Method {
		case "initialize":
			ready = true
			version := req.Params.ProtocolVersion
			switch version {
			case "2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25":
			default:
				version = "2025-11-25"
			}
			result = object{"protocolVersion": version, "serverInfo": object{"name": "blackdagger", "version": Version}, "capabilities": object{"tools": object{}}}
		case "ping":
			result = object{}
		case "tools/list":
			if !ready {
				break
			}
			list := []object{}
			for _, name := range pilot {
				list = append(list, toolDefinition(name))
			}
			if evidenceScope {
				list = append(list, toolDefinition("compare_reports"))
			}
			if inventoryScope {
				list = append(list, toolDefinition("get_tool_inventory"))
			}
			result = object{"tools": list}
		case "tools/call":
			ws, e := load(dir)
			plain, okArgs := plainStringArgs(req.Params.Arguments)
			var value any
			var allowed bool
			if okArgs && ready && e == nil {
				if slices.Contains(pilot, req.Params.Name) {
					value, allowed = tool(&ws, s, req.Params.Name, plain, localObservation(dir))
				} else {
					value, allowed = scopedTool(dir, &ws, s, req.Params.Name, plain, evidenceScope, inventoryScope)
				}
			}
			auditAction := "summary"
			if req.Params.Name == "compare_reports" {
				auditAction = "mcp.evidence"
			} else if req.Params.Name == "get_tool_inventory" {
				auditAction = "mcp.inventory"
			}
			if (&App{Dir: dir, now: time.Now}).audit(s, auditAction, allowed) != nil || !allowed {
				break
			}
			b, _ := json.Marshal(value)
			result = object{"content": []object{{"type": "text", "text": string(b)}}}
		}
		if result == nil {
			reply["error"] = object{"code": -32601, "message": "Unavailable"}
		} else {
			reply["result"] = result
		}
		if encoder.Encode(reply) != nil {
			return 1
		}
	}
	if scanner.Err() != nil {
		return 1
	}
	return 0
}
