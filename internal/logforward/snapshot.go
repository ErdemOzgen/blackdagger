package logforward

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/atomicfile"
)

// Publish the counter outside Forward's critical section. An unavailable
// management workspace must never block the forwarding queue.
func (a *AsyncSink) publishDrops() {
	defer close(a.snapshotDone)
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	var last uint64
	initialized := false
	for {
		closed := false
		select {
		case <-timer.C:
		case <-a.done:
			closed = true
		}
		count := a.dropped.Load()
		if !initialized || count != last {
			if err := saveDrops(a.opts.SourcesDirectory, count); err == nil {
				initialized, last = true, count
			} else if a.opts.Logger != nil {
				a.opts.Logger.Warn("Cannot publish log forwarding statistics", "event", "snapshot_unavailable")
			}
		}
		if closed {
			return
		}
	}
}

func saveDrops(dir string, count uint64) error {
	invalid := errors.New("invalid sources file")
	if !filepath.IsAbs(dir) {
		return invalid
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return invalid
	}
	file := filepath.Join(dir, "sources.json")
	const limit = 1 << 20
	data := map[string]json.RawMessage{}
	if info, err = os.Lstat(file); err == nil {
		if !info.Mode().IsRegular() || info.Size() > limit {
			return invalid
		}
		b, err := os.ReadFile(file)
		if err != nil || json.Unmarshal(b, &data) != nil || data == nil {
			return invalid
		}
		for k := range data {
			if strings.EqualFold(k, "dropped") {
				delete(data, k)
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	data["dropped"], _ = json.Marshal(count)
	updated, err := json.Marshal(data)
	if err != nil || len(updated) > limit {
		return invalid
	}
	return atomicfile.Replace(file, updated)
}
