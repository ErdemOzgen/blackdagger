package management

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

type component struct{ Name, Version, Platform, Source, File, SHA256, State, Reason string }

func inventory(dir string) []component {
	var manifest struct {
		Schema     int
		Components []component
	}
	out := []component{}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return out
	}
	defer root.Close()
	data, e := root.ReadFile("inventory.json")
	if e == nil && json.Unmarshal(data, &manifest) == nil && manifest.Schema == 1 {
		out = manifest.Components
	}
	if len(out) == 0 {
		out = []component{{Name: "Blackcart", Platform: runtime.GOOS + "/" + runtime.GOARCH, Source: "local", Version: "unavailable", File: "blackcart.package"}}
	}
	for i, item := range out {
		status, reason := "unknown", "No trusted digest"
		if !identifier.MatchString(item.Name) || !filepath.IsLocal(item.File) || item.Source != "local" {
			out[i] = component{Name: "Unrecognized", State: "unknown", Reason: "Invalid metadata"}
			continue
		}
		if item.Platform != runtime.GOOS+"/"+runtime.GOARCH {
			status, reason = "incompatible", "Different platform"
		} else if f, err := root.Open(item.File); os.IsNotExist(err) {
			status, reason = "missing", "Optional package is absent"
		} else if err == nil {
			h := sha256.New()
			info, err := f.Stat()
			if err == nil && info.Mode().IsRegular() && info.Size() > 0 {
				if _, err = io.Copy(h, f); err == nil && fmt.Sprintf("%x", h.Sum(nil)) == item.SHA256 {
					status, reason = "verified", "Matches local manifest"
				}
			}
			f.Close()
		}
		out[i].State = status
		out[i].Reason = reason
	}
	return out
}
