package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

type fileResult struct {
	Criterion string `json:"criterion"`
	Verdict   string `json:"verdict"`
	Reason    string `json:"reason"`
}

func checkFiles(root *os.Root, checks []fileCheck, phase string) ([]fileResult, int) {
	results := make([]fileResult, 0, len(checks))
	code := 0
	for _, check := range checks {
		verdict, reason := checkFile(root, check, phase)
		results = append(results, fileResult{Criterion: check.Criterion, Verdict: verdict, Reason: reason})
		switch verdict {
		case "fail":
			code = 1
		case "unverified":
			if code == 0 {
				code = 3
			}
		}
	}
	return results, code
}

func checkFile(root *os.Root, check fileCheck, phase string) (string, string) {
	info, err := root.Lstat(check.Path)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return "unverified", err.Error()
	}
	if phase == "before" {
		if missing {
			return "pass", fmt.Sprintf("output %q is absent", check.Path)
		}
		return "fail", fmt.Sprintf("output %q already exists; use a clean fixture", check.Path)
	}
	if missing {
		return "fail", fmt.Sprintf("output %q is missing", check.Path)
	}
	if !info.Mode().IsRegular() {
		return "fail", fmt.Sprintf("output %q is not a regular file", check.Path)
	}
	file, err := root.Open(check.Path)
	if err != nil {
		return "unverified", err.Error()
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(len(check.Text))+1))
	if err != nil {
		return "unverified", err.Error()
	}
	if string(data) != check.Text {
		return "fail", fmt.Sprintf("output %q differs from the expected bytes", check.Path)
	}
	return "pass", fmt.Sprintf("output %q contains the exact expected bytes", check.Path)
}
