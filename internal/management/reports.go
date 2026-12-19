package management

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
)

type Finding struct {
	ID       string `json:"id"`
	Rule     string `json:"rule"`
	Location string `json:"location"`
}
type Report struct {
	ID      string    `json:"id"`
	Partial bool      `json:"partial"`
	Items   []Finding `json:"items"`
}
type Comparison struct {
	Baseline, Current                   string
	Partial                             bool
	New, Continuing, Unresolved, Closed []string
}

var findingID = regexp.MustCompile(`^F-[0-9]{1,12}$`)
var reportID = regexp.MustCompile(`^[A-Z]-[0-9]{1,12}$`)
var safeField = regexp.MustCompile(`^[a-zA-Z0-9-]{1,64}$`)
var invalidReport = errors.New("INVALID_REPORT")

func parseReport(data []byte) (Report, error) {
	var r Report
	if len(data) > MaxBytes || !json.Valid(data) || bytes.Contains(data, []byte(`"$ref"`)) || bytes.Contains(data, []byte(`"externalPropertyFileReferences"`)) {
		return r, invalidReport
	}
	var source struct {
		Version string
		Runs    []struct {
			AutomationDetails struct{ ID string }
			Properties        struct{ Partial bool }
			Results           []struct {
				RuleID     string
				Properties struct{ ID, Location string }
			}
		}
	}
	if json.Unmarshal(data, &source) != nil {
		return r, invalidReport
	}
	if source.Version == "2.1.0" && len(source.Runs) == 1 {
		run := source.Runs[0]
		r.ID = run.AutomationDetails.ID
		r.Partial = run.Properties.Partial
		for _, item := range run.Results {
			r.Items = append(r.Items, Finding{item.Properties.ID, item.RuleID, item.Properties.Location})
		}
	} else {
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if dec.Decode(&r) != nil {
			return Report{}, invalidReport
		}
	}
	if !reportID.MatchString(r.ID) || r.Items == nil || len(r.Items) > 5000 {
		return Report{}, invalidReport
	}
	seen := map[string]bool{}
	for _, f := range r.Items {
		if !findingID.MatchString(f.ID) || !safeField.MatchString(f.Rule) || !safeField.MatchString(f.Location) || seen[f.ID] {
			return Report{}, invalidReport
		}
		seen[f.ID] = true
	}
	sort.Slice(r.Items, func(i, j int) bool { return r.Items[i].ID < r.Items[j].ID })
	return r, nil
}
func storeReport(ws *Workspace, project string, r Report) bool {
	for _, prior := range ws.Reports[project] {
		if prior.ID == r.ID {
			return reflect.DeepEqual(r, prior)
		}
	}
	ws.Reports[project] = append(ws.Reports[project], r)
	delete(ws.Tasks, project)
	return true
}
func compare(reports []Report) Comparison {
	c := Comparison{Partial: true, New: []string{}, Continuing: []string{}, Unresolved: []string{}, Closed: []string{}}
	if len(reports) < 2 {
		return c
	}
	before, after := reports[len(reports)-2], reports[len(reports)-1]
	c.Baseline = before.ID
	c.Current = after.ID
	c.Partial = after.Partial || before.Partial
	old := map[string]Finding{}
	for _, f := range before.Items {
		old[f.ID] = f
	}
	for _, f := range after.Items {
		if prev, ok := old[f.ID]; ok {
			if prev != f {
				c.Partial = true
				continue
			}
			c.Continuing = append(c.Continuing, f.ID)
			delete(old, f.ID)
		} else {
			c.New = append(c.New, f.ID)
		}
	}
	for k := range old {
		c.Unresolved = append(c.Unresolved, k)
	}
	sort.Strings(c.Unresolved)
	return c
}
func bounded(path string) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if len(b) > MaxBytes {
		return nil, invalidReport
	}
	return b, e
}
func Quality(path string, out *json.Encoder) int {
	b, e := bounded(path)
	r, err := parseReport(b)
	status := 0
	switch {
	case e != nil || err != nil:
		status = 2
	case r.Partial:
		status = 3
	case len(r.Items) > 0:
		status = 1
	}
	out.Encode(object{"decision": []string{"pass", "fail", "invalid", "incomplete"}[status], "code": status})
	return status
}

// Read only pre-exported metadata, never provider addresses or embedded scripts.
func sources(dir string) object {
	var data struct {
		Selected string
		Runs     []struct {
			Repo    string
			Expired bool
		}
		Dropped          uint64
		Before, After    json.RawMessage
		API, PreviousAPI json.RawMessage
	}
	b, e := bounded(filepath.Join(dir, "sources.json"))
	if e != nil || json.Unmarshal(b, &data) != nil {
		return object{"artifact": "unknown", "delivery": "unknown", "apiReady": true}
	}
	artifact := "unknown"
	for _, run := range data.Runs {
		if run.Repo == data.Selected && data.Selected != "" {
			artifact = "available"
			if run.Expired {
				artifact = "expired"
			}
		}
	}
	delivery := "connected"
	if data.Dropped > 0 {
		delivery = "degraded"
	}
	before, _ := components(data.Before)
	after, unknown := components(data.After)
	removed := 0
	for k := range before {
		if !after[k] {
			removed++
		}
	}
	return object{"artifact": artifact, "delivery": delivery, "dropped": data.Dropped, "apiReady": true, "removedComponents": removed, "unknownLicenses": unknown, "inventory": "unverified", "operationDelta": operations(data.API) - operations(data.PreviousAPI)}
}
func components(data []byte) (map[string]bool, int) {
	var source struct {
		Components []struct {
			Name     string
			Licenses []struct{ License struct{ ID string } }
		}
		Packages []struct{ Name, LicenseDeclared string }
	}
	json.Unmarshal(data, &source)
	names := map[string]bool{}
	unknown := 0
	for _, c := range source.Components {
		names[c.Name] = true
		if len(c.Licenses) == 0 || c.Licenses[0].License.ID == "" {
			unknown++
		}
	}
	for _, p := range source.Packages {
		names[p.Name] = true
		if p.LicenseDeclared == "" || p.LicenseDeclared == "NOASSERTION" {
			unknown++
		}
	}
	return names, unknown
}
func operations(data []byte) int {
	var source struct {
		Paths map[string]map[string]json.RawMessage
		Item  []struct{ Request struct{ Method string } }
	}
	json.Unmarshal(data, &source)
	n := 0
	for _, methods := range source.Paths {
		for k := range methods {
			switch k {
			case "get", "post", "delete", "put", "patch", "head", "options":
				n++
			}
		}
	}
	for _, item := range source.Item {
		if item.Request.Method != "" {
			n++
		}
	}
	return n
}
