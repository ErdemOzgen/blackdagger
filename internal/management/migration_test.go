package management

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG09K04Snapshot(t *testing.T) {
	for _, folder := range []string{"legacy/data", "xdg/history"} {
		dir := t.TempDir()
		src := t.TempDir()
		must(t, os.MkdirAll(filepath.Join(src, folder), 0700) == nil)
		original := `{"RequestId":"one","Status":4,"StartedAt":"2026-01-01T10:00:00Z","Params":"QA_PRIVATE_47"}`
		file := filepath.Join(src, folder, "history.dat")
		os.WriteFile(file, []byte(original), 0600)
		os.WriteFile(filepath.Join(src, "sample.suspend"), nil, 0600)
		mapping := filepath.Join(src, "map.json")
		data, _ := json.Marshal([]object{{"workflowId": "w-1", "history": folder, "flag": "sample.suspend"}})
		os.WriteFile(mapping, data, 0600)
		must(t, ImportSnapshot(dir, src, mapping) == nil && ImportSnapshot(dir, src, mapping) != nil)
		ws, e := load(dir)
		w := ws.Workflows[0]
		must(t, e == nil && w.Suspended && len(w.History) == 1 && w.History[0].ID == "one")
		b, _ := os.ReadFile(file)
		out, _ := os.ReadFile(filepath.Join(dir, "workspace.json"))
		must(t, string(b) == original && !strings.Contains(string(out), "QA_PRIVATE"))
	}
}
