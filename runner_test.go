package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fixtureDesktop struct {
	dir      string
	captures int
	actions  []action
}

func (d *fixtureDesktop) capture(context.Context) ([]byte, error) {
	d.captures++
	return []byte(fmt.Sprintf("image-%d", d.captures)), nil
}

func (d *fixtureDesktop) perform(_ context.Context, a action) error {
	d.actions = append(d.actions, a)
	return os.WriteFile(filepath.Join(d.dir, "returned.txt"), []byte("fixture\n"), 0600)
}

func TestRunFromDriverThroughIndependentJudge(t *testing.T) {
	dir := t.TempDir()
	files, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	var requests []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var input struct {
			Model    string `json:"model"`
			Messages []struct {
				Content json.RawMessage `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil || len(input.Messages) != 2 {
			t.Errorf("invalid request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests = append(requests, input.Model)
		user := string(input.Messages[1].Content)
		if req.URL.Path != "/v1/chat/completions" || req.Header.Get("Authorization") != "Bearer test" {
			t.Error("incorrect endpoint or API key")
		}
		var reply string
		switch input.Model {
		case "driver":
			if strings.Contains(user, "private rubric") || strings.Count(user, "data:image/jpeg") != 1 {
				t.Error("driver should get one image and no judge rubric")
			}
			if len(requests) == 1 {
				reply = `{"kind":"click","x":500,"y":250}`
			} else {
				reply = `{"kind":"finish","outcome":"done","note":"output appears in Finder"}`
			}
		case "judge":
			if !strings.Contains(user, "frame-01.jpg") || !strings.Contains(user, "private rubric") || strings.Count(user, "data:image/jpeg") != 2 {
				t.Error("judge is missing trace or visual evidence")
			}
			reply = `{"summary":"Output appeared in Finder.","friction":[],"criteria":[` +
				`{"id":"visible","verdict":"pass","reason":"Finder shows it","screenshots":["frame-01.jpg"]},` +
				`{"id":"bytes","verdict":"fail","reason":"incorrect model inference","screenshots":[]}]}`
		default:
			t.Errorf("unexpected model: %s", input.Model)
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{
			map[string]any{"message": map[string]string{"content": reply}},
		}})
	}))
	defer api.Close()
	d := &fixtureDesktop{dir: dir}
	r := runner{
		desktop: d, dir: dir, files: files,
		driver: chatModel{api.Client(), api.URL + "/v1/chat/completions", "test", "driver"},
		judge:  chatModel{api.Client(), api.URL + "/v1/chat/completions", "test", "judge"},
	}
	result := report{Scenario: scenario{
		Task: "Copy the fixture", MaxActions: 2,
		Criteria:    []criterion{{"visible", "private rubric"}, {"bytes", "exact contents"}},
		VerifyFiles: []fileCheck{{"bytes", "returned.txt", "fixture\n"}},
	}}
	if err := r.run(context.Background(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != "pass" || result.DriverStop != "done" || result.Actions != 1 ||
		len(result.Steps) != 2 || result.Steps[0].Frame != "frame-01.jpg" ||
		d.captures != 2 || len(d.actions) != 1 || result.Assessment.Criteria[1].Verdict != "pass" {
		t.Fatalf("unexpected report: %+v", result)
	}
	if err := r.run(context.Background(), &report{Scenario: result.Scenario}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("dirty fixture should reject a rerun, got %v", err)
	}
}

func TestRejectUnknownScreenshot(t *testing.T) {
	r := report{Scenario: scenario{Criteria: []criterion{{"visible", "visible"}}}, Frames: []string{"frame-00.jpg"}}
	a := &assessment{
		Summary:  "Appears correct",
		Criteria: []finding{{ID: "visible", Verdict: "pass", Reason: "visible", Screenshots: []string{"frame-01.jpg"}}},
	}
	if err := score(&r, a); err == nil || !strings.Contains(err.Error(), "unknown screenshot") {
		t.Fatalf("expected unknown screenshot error, got %v", err)
	}
}

func TestTypingUsesPhysicalKeysForShiftedCharacters(t *testing.T) {
	for _, test := range []struct {
		character byte
		code      uint16
		flags     uint64
	}{{'A', 0, modifiers["shift"]}, {'a', 0, 0}, {':', 41, modifiers["shift"]}, {'/', 44, 0}, {'?', 44, modifiers["shift"]}} {
		code, flags := typingKey(test.character)
		if code != test.code || flags != test.flags {
			t.Errorf("typing %q = (%d, %d), want (%d, %d)", test.character, code, flags, test.code, test.flags)
		}
	}
}
