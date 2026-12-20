package management

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Only local, bounded data operations. Never interpret a template as a program.
var actionFields = map[string][]string{
	"noop": {}, "log.write": {"message"}, "human.task": {"message"}, "outputs.write": {"value"},
	"artifact.write": {"key", "value"}, "artifact.read": {"key"}, "artifact.list": {},
	"state.set": {"key", "value"}, "state.get": {"key"}, "state.list": {}, "state.delete": {"key"}, "state.diff": {},
	"data.pick": {"json", "key"}, "data.convert": {"json"}, "jq.filter": {"expression", "json"},
	"template.render": {"text", "json"},
}

type actionTemplate struct {
	Action string            `yaml:"action"`
	With   map[string]string `yaml:"with"`
}
type customAction struct {
	Input struct {
		Type       string
		Additional *bool `yaml:"additionalProperties"`
		Required   []string
		Properties map[string]struct{ Type string }
	} `yaml:"input_schema"`
	Template actionTemplate
}

var ref = regexp.MustCompile(`\{\{\s*\.input\.([A-Za-z0-9_-]+)\s*\}\}`)
var actionName = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

func (c customAction) valid() bool {
	schema := c.Input
	if schema.Type != "object" || schema.Additional == nil || *schema.Additional {
		return false
	}
	for _, k := range schema.Required {
		if _, ok := schema.Properties[k]; !ok {
			return false
		}
	}
	for name, prop := range schema.Properties {
		if !identifier.MatchString(name) {
			return false
		}
		switch prop.Type {
		case "integer", "string", "boolean", "number":
		default:
			return false
		}
	}
	fields, ok := actionFields[c.Template.Action]
	if !ok || len(fields) != len(c.Template.With) {
		return false
	}
	for _, f := range fields {
		s, ok := c.Template.With[f]
		if !ok {
			return false
		}
		for _, match := range ref.FindAllStringSubmatch(s, -1) {
			if _, ok := schema.Properties[match[1]]; !ok {
				return false
			}
		}
	}
	return true
}
func interpolate(text string, data map[string]any) (string, bool) {
	// A single replacement pass also prevents recursive interpolation.
	var b strings.Builder
	start := 0
	for _, m := range ref.FindAllStringSubmatchIndex(text, -1) {
		v, ok := data[text[m[2]:m[3]]]
		if !ok {
			return "", false
		}
		value := fmt.Sprint(v)
		if b.Len()+m[0]-start+len(value) > 4096 {
			return "", false
		}
		b.WriteString(text[start:m[0]])
		b.WriteString(value)
		start = m[1]
	}
	b.WriteString(text[start:])
	return b.String(), b.Len() <= 4096
}
func compileAction(s *Step, defs map[string]customAction) bool {
	if s.Executor != "" || s.Script != "" || s.Command != "" {
		return false
	}
	if c, ok := defs[s.Action]; ok {
		for _, key := range c.Input.Required {
			if _, ok := s.With[key]; !ok {
				return false
			}
		}
		for key, val := range s.With {
			kind := c.Input.Properties[key].Type
			switch val.(type) {
			case int:
				if kind != "integer" && kind != "number" {
					return false
				}
			case float64:
				if kind != "number" {
					return false
				}
			case bool:
				if kind != "boolean" {
					return false
				}
			case string:
				if kind != "string" {
					return false
				}
			default:
				return false
			}
		}
		values := map[string]any{}
		for key, text := range c.Template.With {
			value, ok := interpolate(text, s.With)
			if !ok {
				return false
			}
			values[key] = value
		}
		s.Action = c.Template.Action
		s.With = values
	}
	fields, ok := actionFields[s.Action]
	if !ok || len(fields) != len(s.With) {
		return false
	}
	for _, key := range fields {
		text, ok := s.With[key].(string)
		if !ok || len(text) > 4096 || strings.ContainsAny(text, "\x00\r\n") || sensitive.MatchString(text) {
			return false
		}
		if key == "key" && !identifier.MatchString(text) {
			return false
		}
	}
	if strings.HasPrefix(s.Action, "data.") || s.Action == "jq.filter" || s.Action == "template.render" {
		_, code := runAction(*s, nil, nil, nil)
		return code == ""
	}
	return true
}
func runAction(s Step, state, initial, artifacts map[string]string) (string, string) {
	arg := func(name string) string { v, _ := s.With[name].(string); return v }
	key := arg("key")
	table := state
	if strings.HasPrefix(s.Action, "artifact.") {
		table = artifacts
	}
	switch s.Action {
	case "noop":
		return "ok", ""
	case "human.task", "log.write":
		return arg("message"), ""
	case "outputs.write":
		return arg("value"), ""
	case "artifact.write", "state.set":
		if _, ok := table[key]; !ok && len(table) >= 100 {
			return "", "LIMIT"
		}
		table[key] = arg("value")
		return "stored " + key, ""
	case "state.get", "artifact.read":
		v, ok := table[key]
		if !ok {
			return "", "NOT_FOUND"
		}
		return v, ""
	case "state.delete":
		delete(table, key)
		return "removed " + key, ""
	case "state.list", "artifact.list", "state.diff":
		keys := []string{}
		for k, v := range table {
			if old, ok := initial[k]; s.Action != "state.diff" || !ok || old != v {
				keys = append(keys, k)
			}
		}
		if s.Action == "state.diff" {
			for k := range initial {
				if _, ok := table[k]; !ok {
					keys = append(keys, k)
				}
			}
		}
		sort.Strings(keys)
		return strings.Join(keys, ", "), ""
	case "jq.filter", "":
		text, expr := arg("json"), arg("expression")
		if s.Action == "" {
			text, expr = s.Script, s.Command
		}
		var data struct{ Items []int }
		if json.Unmarshal([]byte(text), &data) != nil || data.Items == nil {
			return "", "INPUT"
		}
		n, code := calculate(expr, data.Items)
		return fmt.Sprint(n), code
	case "data.pick", "data.convert", "template.render":
		var obj map[string]any
		dec := json.NewDecoder(strings.NewReader(arg("json")))
		dec.UseNumber()
		if !json.Valid([]byte(arg("json"))) || dec.Decode(&obj) != nil || obj == nil {
			return "", "INPUT"
		}
		if s.Action == "template.render" {
			v, ok := interpolate(arg("text"), obj)
			if !ok {
				return "", "INPUT"
			}
			return v, ""
		}
		var out any = obj
		if s.Action == "data.pick" {
			v, ok := obj[key]
			if !ok {
				return "", "MISSING"
			}
			out = v
		}
		b, err := json.Marshal(out)
		if err == nil && len(b) <= 4096 {
			return string(b), ""
		}
	}
	return "", "UNSUPPORTED_ACTION"
}
