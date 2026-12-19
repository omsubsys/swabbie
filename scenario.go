package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type scenario struct {
	ID          string      `json:"id"`
	Task        string      `json:"task"`
	Setup       []string    `json:"setup"`
	Criteria    []criterion `json:"criteria"`
	MaxActions  int         `json:"max_actions"`
	VerifyFiles []fileCheck `json:"verify_files,omitempty"`
}

type criterion struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

type fileCheck struct {
	Criterion string `json:"criterion"`
	Path      string `json:"path"`
	Text      string `json:"text"`
}

func decode(reader io.Reader, target any) error {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON value")
	}
	return nil
}

func loadScenario(path string) (scenario, error) {
	var s scenario
	file, err := os.Open(path)
	if err != nil {
		return s, err
	}
	defer file.Close()
	if err := decode(file, &s); err != nil {
		return s, err
	}
	if strings.TrimSpace(s.ID) == "" || strings.TrimSpace(s.Task) == "" ||
		len(s.Criteria) == 0 || s.MaxActions < 1 || s.MaxActions > 40 {
		return s, fmt.Errorf("scenario requires id, task, criteria, and max_actions between 1 and 40")
	}
	var ids []string
	for _, c := range s.Criteria {
		if strings.TrimSpace(c.ID) == "" || strings.TrimSpace(c.Description) == "" || slices.Contains(ids, c.ID) {
			return s, fmt.Errorf("criteria need unique, nonempty IDs and descriptions")
		}
		ids = append(ids, c.ID)
	}
	var checked []string
	for _, check := range s.VerifyFiles {
		if !filepath.IsLocal(check.Path) || filepath.Clean(check.Path) == "." ||
			!slices.Contains(ids, check.Criterion) || slices.Contains(checked, check.Criterion) {
			return s, fmt.Errorf("verify_files requires a local relative file path and one check per known criterion")
		}
		checked = append(checked, check.Criterion)
	}
	return s, nil
}
