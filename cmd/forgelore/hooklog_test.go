package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestASwallowedHookErrorShowsInDoctor is ADR-0007's promise: the agent sees
// nothing, and the person who asks can still find out what went wrong.
func TestASwallowedHookErrorShowsInDoctor(t *testing.T) {
	dir := newProject(t)
	missing := filepath.Join(dir, "no-such-mapping.json")

	out := mustCLI(t, dir, hookPayload("PostToolUseFailure", "s1", "go build ./...", "x"),
		"hook", "--mapping", missing)
	if out != "" {
		t.Fatalf("a failing hook answered the agent: %q", out)
	}

	doctor := mustCLI(t, dir, "", "doctor")
	if !strings.Contains(doctor, "hook errors") || !strings.Contains(doctor, "no-such-mapping.json") {
		t.Errorf("doctor does not show the swallowed error:\n%s", doctor)
	}
	if strings.Contains(doctor, "nothing to report") {
		t.Errorf("doctor says nothing to report with an error logged:\n%s", doctor)
	}
}

func TestHookErrorLogStaysSmallAndRedacted(t *testing.T) {
	root := t.TempDir()
	long := strings.Repeat("x", 500)
	for i := 0; i < 1000; i++ {
		appendHookError(root, "claude-code", errors.New("bad --api-key abcd1234efgh5678 "+long))
	}
	data, err := os.ReadFile(filepath.Join(root, hookLogFile))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > hookLogMax {
		t.Errorf("the log is %d bytes, over its %d byte ceiling", len(data), hookLogMax)
	}
	if strings.Contains(string(data), "abcd1234efgh5678") {
		t.Error("a secret reached the hook error log")
	}
	if !strings.HasSuffix(string(data), "\n") || strings.Count(string(data), "\n") < 2 {
		t.Errorf("the log lost its lines:\n%.300s", data)
	}
	lines := readHookErrors(root)
	if len(lines) == 0 || !strings.Contains(lines[len(lines)-1], "claude-code") {
		t.Errorf("the newest line is not last: %v", lines)
	}
}
