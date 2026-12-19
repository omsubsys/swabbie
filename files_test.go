package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileEvidenceRequiresFreshExactOutput(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	check := fileCheck{Criterion: "returned", Path: "returned.txt", Text: "fixture\n"}
	assert := func(phase, want string, wantCode int) {
		t.Helper()
		got, code := checkFiles(root, []fileCheck{check}, phase)
		if code != wantCode || len(got) != 1 || got[0].Verdict != want || got[0].Criterion != check.Criterion {
			t.Fatalf("phase %s: got %+v (exit %d), want %s (exit %d)", phase, got, code, want, wantCode)
		}
	}
	assert("before", "pass", 0)
	assert("after", "fail", 1)
	if err := os.WriteFile(filepath.Join(dir, check.Path), []byte("fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	assert("after", "pass", 0)
	assert("before", "fail", 1)
	if err := os.WriteFile(filepath.Join(dir, check.Path), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	assert("after", "fail", 1)
}

func TestFileEvidenceCannotFollowPathOutsideRoot(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "receipt.txt"), []byte("fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "external")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	check := fileCheck{Criterion: "returned", Path: "external/receipt.txt", Text: "fixture\n"}
	if got, code := checkFiles(root, []fileCheck{check}, "after"); code != 3 || got[0].Verdict != "unverified" {
		t.Fatalf("expected unverified escape, got %+v (exit %d)", got, code)
	}
}
