package dag

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type legacyStaticReport struct {
	Category  string   `json:"category"`
	File      string   `json:"file"`
	ClassicOK bool     `json:"classicOk"`
	Error     string   `json:"error,omitempty"`
	Steps     int      `json:"steps"`
	Executors []string `json:"executors"`
	Schedule  int      `json:"scheduleCount"`
	HasParams bool     `json:"hasParams"`
}

// TestLegacyFlowStaticCompatibility statically parses all 64 historical workflow
// files with LoadWithoutEval (no env expansion, no execution) when the sibling
// flow/ checkout is present.
func TestLegacyFlowStaticCompatibility(t *testing.T) {
	flowRoot := filepath.Join("..", "..", "..", "flow")
	if _, err := os.Stat(flowRoot); os.IsNotExist(err) {
		t.Skip("sibling flow/ repositories not present")
	}

	categories := []struct {
		name     string
		expected int
	}{
		{"default", 14},
		{"cart", 40},
		{"devsecops", 10},
	}

	var reports []legacyStaticReport
	for _, cat := range categories {
		dir := filepath.Join(flowRoot, "blackdagger-"+cat.name)
		topLevel, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
		if err != nil {
			t.Fatalf("glob top-level %s: %v", cat.name, err)
		}
		if len(topLevel) != 0 {
			t.Fatalf("category %s: expected 0 top-level legacy files (moved to legacy-archive/), got %d", cat.name, len(topLevel))
		}
		matches, err := filepath.Glob(filepath.Join(dir, "legacy-archive", "*.yaml"))
		if err != nil {
			t.Fatalf("glob %s: %v", cat.name, err)
		}
		sort.Strings(matches)
		if len(matches) != cat.expected {
			t.Fatalf("category %s: got %d legacy files, want %d", cat.name, len(matches), cat.expected)
		}
		for _, file := range matches {
			rep := legacyStaticReport{
				Category: cat.name,
				File:     filepath.Base(file),
			}
			d, err := LoadWithoutEval(file)
			if err != nil {
				rep.Error = err.Error()
			} else {
				rep.ClassicOK = true
				rep.Steps = len(d.Steps)
				rep.Schedule = len(d.Schedule)
				rep.HasParams = len(d.Params) > 0
				execSet := map[string]bool{}
				for _, s := range d.Steps {
					ex := s.ExecutorConfig.Type
					if ex == "" {
						ex = "command"
					}
					execSet[ex] = true
				}
				for k := range execSet {
					rep.Executors = append(rep.Executors, k)
				}
				sort.Strings(rep.Executors)
			}
			reports = append(reports, rep)
		}
	}

	if len(reports) != 64 {
		t.Fatalf("expected 64 historical workflows, got %d", len(reports))
	}
	if outPath := os.Getenv("BLACKDAGGER_LEGACY_REPORT_OUT"); outPath != "" {
		b, err := json.MarshalIndent(reports, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(outPath, append(b, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
	okCount, errCount := 0, 0
	for _, r := range reports {
		if r.ClassicOK {
			okCount++
		} else {
			errCount++
			t.Logf("CLASSIC_PARSE_ERROR %s/%s: %s", r.Category, r.File, r.Error)
		}
	}
	t.Logf("Static Classic compatibility: %d parsed cleanly, %d parse/schema errors out of %d total", okCount, errCount, len(reports))
}
