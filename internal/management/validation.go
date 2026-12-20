package management

import (
	"encoding/json"
	"fmt"
	"go.yaml.in/yaml/v3"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Step struct {
	Action   string         `json:"action,omitempty" yaml:"action,omitempty"`
	With     map[string]any `json:"-" yaml:"with,omitempty"`
	Name     string         `json:"name" yaml:"name"`
	Depends  []string       `json:"depends" yaml:"depends"`
	Executor string         `json:"-" yaml:"executor"`
	Command  string         `json:"-" yaml:"command"`
	Script   string         `json:"-" yaml:"script"`
}
type document struct {
	Actions map[string]customAction
	Name    string
	Steps   []Step
	Imports []string
}
type Validation struct {
	Code  string `json:"code"`
	Field string `json:"field,omitempty"`
	Steps []Step `json:"steps,omitempty"`
}

func invalid(code, field string) Validation { return Validation{Code: code, Field: field} }
func Validate(text string) Validation       { return validate(nil, "", text, map[string]bool{}) }
func ValidateFile(dir, name string) Validation {
	root, e := os.OpenRoot(dir)
	if e != nil {
		return invalid("ROOT", "imports")
	}
	defer root.Close()
	return validate(root, name, "", map[string]bool{})
}
func validate(root *os.Root, name, text string, seen map[string]bool) Validation {
	if name != "" {
		if !filepath.IsLocal(name) || seen[name] || len(seen) >= 32 {
			return invalid("IMPORT", "imports")
		}
		seen[name] = true
		f, e := root.Open(name)
		if e != nil {
			return invalid("IMPORT", "imports")
		}
		b, e := io.ReadAll(io.LimitReader(f, MaxBytes+1))
		f.Close()
		if e != nil {
			return invalid("IMPORT", "imports")
		}
		text = string(b)
	}
	if len(text) > MaxBytes {
		return invalid("SIZE", "document")
	}
	var d document
	dec := yaml.NewDecoder(strings.NewReader(text))
	dec.KnownFields(true)
	if dec.Decode(&d) != nil || dec.Decode(&struct{}{}) != io.EOF {
		return invalid("YAML", "document")
	}
	if !identifier.MatchString(d.Name) {
		return invalid("FIELD", "name")
	}
	for key, c := range d.Actions {
		if _, reserved := actionFields[key]; reserved || !actionName.MatchString(key) || !c.valid() {
			return invalid("SCHEMA", "actions")
		}
	}
	for i := range d.Steps {
		s := &d.Steps[i]
		if s.Action != "" || s.With != nil {
			if !compileAction(s, d.Actions) {
				return invalid("ACTION", fmt.Sprintf("steps[%d].action", i))
			}
		}
	}
	for _, sub := range d.Imports {
		if root == nil || filepath.IsAbs(sub) {
			return invalid("IMPORT", "imports")
		}
		v := validate(root, filepath.Join(filepath.Dir(name), sub), "", seen)
		if v.Code != "OK" {
			return v
		}
		d.Steps = append(d.Steps, v.Steps...)
	}
	if len(d.Steps) < 1 || len(d.Steps) > 100 {
		return invalid("FIELD", "steps")
	}
	index := map[string]Step{}
	for i, s := range d.Steps {
		if !identifier.MatchString(s.Name) || index[s.Name].Name != "" {
			return invalid("FIELD", fmt.Sprintf("steps[%d].name", i))
		}
		index[s.Name] = s
	}
	order := []Step{}
	visiting := map[string]bool{}
	done := map[string]bool{}
	var visit func(string) string
	visit = func(k string) string {
		if visiting[k] {
			return "CYCLE"
		}
		if done[k] {
			return ""
		}
		s, ok := index[k]
		if !ok {
			return "MISSING"
		}
		visiting[k] = true
		for _, parent := range s.Depends {
			if err := visit(parent); err != "" {
				return err
			}
		}
		delete(visiting, k)
		done[k] = true
		order = append(order, s)
		return ""
	}
	for i, s := range d.Steps {
		if e := visit(s.Name); e != "" {
			return invalid(e, fmt.Sprintf("steps[%d].depends", i))
		}
	}
	for i, s := range d.Steps {
		field := fmt.Sprintf("steps[%d].", i)
		if s.Action != "" {
			continue
		}
		if s.Executor != "jq" {
			return invalid("UNSUPPORTED_EXECUTOR", field+"executor")
		}
		var data struct {
			Items []int `json:"items"`
		}
		if json.Unmarshal([]byte(s.Script), &data) != nil || data.Items == nil {
			return invalid("INPUT", field+"script")
		}
		if _, code := calculate(s.Command, data.Items); code != "" {
			return invalid(code, field+"command")
		}
	}
	return Validation{Code: "OK", Steps: order}
}

// Resolve editor imports only inside the selected workspace's definitions directory.
func validateEditor(dir, text string) Validation {
	root, e := os.OpenRoot(filepath.Join(dir, "definitions"))
	if e != nil {
		return Validate(text)
	}
	defer root.Close()
	return validate(root, "", text, map[string]bool{})
}
