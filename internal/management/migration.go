package management

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ImportSnapshot requires an explicit mapping. Directory names in v1 depend on
// historical absolute paths, so deriving identity from display names loses data.
func ImportSnapshot(dir, source, mapping string) error {
	bad := errors.New("INVALID_SNAPSHOT")
	if _, e := os.Lstat(filepath.Join(dir, "workspace.json")); !os.IsNotExist(e) {
		return bad
	}
	data, e := bounded(mapping)
	if e != nil {
		return bad
	}
	var rows []struct{ WorkflowID, History, Flag, Definition string }
	if json.Unmarshal(data, &rows) != nil || len(rows) == 0 {
		return bad
	}
	root, e := os.OpenRoot(source)
	if e != nil {
		return e
	}
	defer root.Close()
	ws := Workspace{Schema: 2}
	seen := map[string]bool{}
	for _, row := range rows {
		if !identifier.MatchString(row.WorkflowID) || sensitive.MatchString(row.WorkflowID) || ws.find("Alpha", row.WorkflowID) != nil {
			return bad
		}
		wf := Workflow{ID: row.WorkflowID, Project: "Alpha", Revision: 1}
		if row.Definition != "" {
			f, e := root.Open(row.Definition)
			if e != nil {
				return bad
			}
			b, e := io.ReadAll(io.LimitReader(f, MaxBytes+1))
			f.Close()
			if e != nil || Validate(string(b)).Code != "OK" {
				return bad
			}
			wf.YAML = string(b)
		}
		if row.Flag != "" {
			_, e := root.Stat(row.Flag)
			if e != nil && !os.IsNotExist(e) {
				return bad
			}
			wf.Suspended = e == nil
		}
		folder, e := root.OpenRoot(row.History)
		if e != nil {
			return bad
		}
		records, e := legacyRecords(folder, seen)
		folder.Close()
		if e != nil {
			return e
		}
		wf.History = records
		ws.Workflows = append(ws.Workflows, wf)
	}
	return save(dir, ws)
}
func legacyRecords(root *os.Root, seen map[string]bool) ([]Record, error) {
	entries, e := root.Open(".")
	if e != nil {
		return nil, e
	}
	files, e := entries.ReadDir(-1)
	entries.Close()
	if e != nil {
		return nil, e
	}
	rows := []Record{}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".dat") {
			continue
		}
		if !file.Type().IsRegular() {
			return nil, errors.New("UNSAFE_FILE")
		}
		f, e := root.Open(file.Name())
		if e != nil {
			return nil, e
		}
		scan := bufio.NewScanner(f)
		scan.Buffer(make([]byte, 4096), MaxBytes)
		var last struct {
			RequestID string
			Status    int
			StartedAt time.Time
		}
		for scan.Scan() {
			if json.Unmarshal(scan.Bytes(), &last) != nil {
				f.Close()
				return nil, errors.New("CORRUPT_HISTORY")
			}
		}
		f.Close()
		if scan.Err() != nil || last.StartedAt.IsZero() || last.Status < 1 || last.Status > 4 || !identifier.MatchString(last.RequestID) || sensitive.MatchString(last.RequestID) || seen[last.RequestID] {
			return nil, errors.New("INVALID_HISTORY")
		}
		seen[last.RequestID] = true
		state := []string{"", "running", "failed", "cancelled", "succeeded"}[last.Status]
		rows = append(rows, Record{ID: last.RequestID, State: state, At: last.StartedAt, Revision: 1, Attempt: 1})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].At.Equal(rows[j].At) {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].At.Before(rows[j].At)
	})
	return rows, nil
}
