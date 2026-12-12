package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forgeprint/forgelore/internal/measure"
)

// TestOutputSizesAreMeasuredNotKept is Faz 17's shadow measurement: how much
// a command's output weighs, written to the ledger so `report` can say
// whether shortening it would ever be worth anything. The output itself
// never reaches disk, and nothing the agent sees changes.
func TestOutputSizesAreMeasuredNotKept(t *testing.T) {
	dir := newProject(t)
	teamConfig(t, dir, "measure.output_sizes: true\n")

	const marker = "NOT-FOR-THE-LEDGER"
	ok := marker + strings.Repeat("a", 5000-len(marker))
	if got := hookContext(t, dir, hookPayload("PostToolUse", "s1", "ls -R", ok)); got != "" {
		t.Errorf("measuring changed what the agent got: %q", got)
	}

	// Claude Code hands a failure over as `error`, middle-truncated with a
	// marker that says how much it cut (code.claude.com/docs/en/hooks).
	failed := marker + strings.Repeat("b", 4000) +
		"\n... [35000 characters truncated] ...\n" + strings.Repeat("c", 4000)
	p := strings.Replace(hookPayload("PostToolUseFailure", "s1", "make", ""), `"tool_response":""`, `"error":`+jsonString(failed), 1)
	mustCLI(t, dir, p, "hook")

	var outputs []measure.Entry
	for _, e := range readLedger(t, dir).Entries {
		if e.Event == measure.EventOutput {
			outputs = append(outputs, e)
		}
	}
	if len(outputs) != 2 {
		t.Fatalf("got %d output lines, want 2", len(outputs))
	}
	if o := outputs[0]; o.Failed || o.OutputChars != 5000 || o.Tool != "Bash" {
		t.Errorf("success line = %+v", o)
	}
	if o := outputs[1]; !o.Failed || o.OutputChars != len(failed)+35000 || o.TruncatedChars != 35000 {
		t.Errorf("failure line = %+v, want %d chars of which 35000 cut before the hook", o, len(failed)+35000)
	}

	_ = filepath.WalkDir(filepath.Join(dir, projectDir, measure.Dir), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if data, _ := os.ReadFile(path); strings.Contains(string(data), marker) {
				t.Errorf("output text reached the ledger in %s", path)
			}
		}
		return nil
	})

	report := mustCLI(t, dir, "", "report")
	for _, want := range []string{"command output", "4,000 to 10,000", "over 30,000"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

func TestOutputSizesAreOffByDefault(t *testing.T) {
	dir := newProject(t)
	hookContext(t, dir, hookPayload("PostToolUse", "s1", "ls", "hello"))
	for _, e := range readLedger(t, dir).Entries {
		if e.Event == measure.EventOutput {
			t.Fatalf("an output line was written with the setting off: %+v", e)
		}
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// TestOutputSizeCountsWhatTheAgentKeptElsewhere replays a real Claude Code
// 2.1.337 payload for a command that printed 99,991 characters. The hook got
// the first 30,000 in tool_response.stdout; the size of the whole is in
// tool_response.persistedOutputSize. Counting only stdout would put every
// large output at exactly 30,000 and hide the band Faz 17 exists to measure.
func TestOutputSizeCountsWhatTheAgentKeptElsewhere(t *testing.T) {
	dir := newProject(t)
	teamConfig(t, dir, "measure.output_sizes: true\n")

	payload, err := os.ReadFile(filepath.Join("..", "..", "testdata", "agents", "claude-code", "2.1.337", "large-output", "PostToolUse-1.json"))
	if err != nil {
		t.Fatal(err)
	}
	mustCLI(t, dir, string(payload), "hook")

	for _, e := range readLedger(t, dir).Entries {
		if e.Event == measure.EventOutput {
			if e.OutputChars != 99991 {
				t.Errorf("output_chars = %d, want 99991 (the size the agent kept, not the 30,000 it sent)", e.OutputChars)
			}
			return
		}
	}
	t.Fatal("no output line was written")
}
