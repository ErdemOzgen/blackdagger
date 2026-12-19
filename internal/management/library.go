package management

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
)

type template struct {
	ID, Category, Title, Description, SHA256, YAML, Mode string
}

func templates() ([]template, error) {
	raw, err := assets.ReadFile("library.json")
	if err != nil {
		return nil, err
	}
	var catalog []template
	if err = json.Unmarshal(raw, &catalog); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, t := range catalog {
		if seen[t.ID] || !identifier.MatchString(t.ID) || fmt.Sprintf("%x", sha256.Sum256([]byte(t.YAML))) != t.SHA256 || Validate(t.YAML).Code != "OK" {
			return nil, errors.New("invalid library")
		}
		seen[t.ID] = true
	}
	return catalog, nil
}

// Match only literal, reviewed operations. User text is never evaluated.
func calculate(expression string, items []int) (int, string) {
	switch expression {
	case ".items | length":
		return len(items), ""
	case ".items | unique | length":
		values := make(map[int]struct{})
		for _, n := range items {
			values[n] = struct{}{}
		}
		return len(values), ""
	case ".items | min", ".items | max":
		if len(items) == 0 {
			return 0, "EMPTY_ARRAY"
		}
		if expression == ".items | min" {
			return slices.Min(items), ""
		}
		return slices.Max(items), ""
	case ".items | add":
		sum := 0
		for _, n := range items {
			if n > 0 && sum > math.MaxInt-n || n < 0 && sum < math.MinInt-n {
				return 0, "OVERFLOW"
			}
			sum += n
		}
		return sum, ""
	}
	return 0, "UNSUPPORTED_EXECUTOR"
}
