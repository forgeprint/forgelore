package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFileReferencesAreFoundAndProseIsNot(t *testing.T) {
	text := "Edit `cmd/forgelore/hook.go:263` and scripts/test.sh, then read docs/plan.md. " +
		"See https://example.com/a/b.md and /Users/dev/x.go and ~/.qwen/settings.json. " +
		"Input/output, and/or, `@forgeprint/forgelore-windows`, `docs/adr/0007*.md` and `<root>/x.go` are not files here. " +
		"`internal/candidate` is a directory, and go.mod could be anywhere."
	got := fileReferences(text)
	want := []string{"cmd/forgelore/hook.go", "scripts/test.sh", "docs/plan.md", "internal/candidate"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestDoctorNamesARecordWhoseFileIsGone is Faz 16 step 1: a record that
// points at a file the project no longer has may be out of date. It is shown,
// not dropped: "x.go was removed, use y.go" is a record whose file is gone on
// purpose.
func TestDoctorNamesARecordWhoseFileIsGone(t *testing.T) {
	dir := newProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pkg", "present.go"), []byte("package p\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustCLI(t, dir, "", "record", "--type", "decision",
		"--title", "Keep the parser in pkg/present.go",
		"--body", "It used to live in `internal/gone/parse.go`.")

	out := mustCLI(t, dir, "", "doctor")
	if !strings.Contains(out, "internal/gone/parse.go") {
		t.Errorf("doctor does not name the missing file:\n%s", out)
	}
	if strings.Contains(out, "missing: internal/gone/parse.go, pkg/present.go") || strings.Contains(out, "missing: pkg/present.go") {
		t.Errorf("doctor names a file that exists:\n%s", out)
	}
	if strings.Contains(out, "nothing to report") {
		t.Errorf("doctor says nothing to report:\n%s", out)
	}
}
