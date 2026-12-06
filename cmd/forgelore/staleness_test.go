package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorNamesItsOwnBinary(t *testing.T) {
	dir := newProject(t)
	out := mustCLI(t, dir, "", "doctor")
	if !strings.Contains(out, "binary   forgelore "+version) {
		t.Errorf("doctor did not say which binary is running:\n%s", out)
	}
}

func TestDoctorSaysARecordTypeIsNewerThanTheBinary(t *testing.T) {
	dir := newProject(t)
	mustCLI(t, dir, "", "record", "--type", "note", "--title", "From the future")
	paths, _ := filepath.Glob(filepath.Join(dir, projectDir, "records", "*.md"))
	if len(paths) != 1 {
		t.Fatalf("want one record, found %d", len(paths))
	}
	b, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	b = []byte(strings.Replace(string(b), "type: note", "type: from_a_later_version", 1))
	if err := os.WriteFile(paths[0], b, 0o644); err != nil {
		t.Fatal(err)
	}

	out := mustCLI(t, dir, "", "doctor")
	for _, want := range []string{"may be out of date", "from_a_later_version"} {
		if !strings.Contains(out, want) {
			t.Errorf("doctor output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "nothing to report") {
		t.Errorf("doctor called a store it cannot fully read clean:\n%s", out)
	}
}

func TestDoctorReadsTagsOnlyInItsOwnRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	saved := version
	version = "v0.2.0"
	t.Cleanup(func() { version = saved })

	tagged := func(t *testing.T, module string) string {
		dir := newProject(t)
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module "+module+"\n\ngo 1.26\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{
			{"init", "-q"},
			{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "x"},
			{"tag", "v0.10.0"},
			{"tag", "v0.3.0-rc.1"},
		} {
			cmd := exec.Command("git", args...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		return dir
	}

	out := mustCLI(t, tagged(t, "github.com/forgeprint/forgelore"), "", "doctor")
	if !strings.Contains(out, "v0.10.0 is tagged here") {
		t.Errorf("doctor missed a newer tag in its own repository:\n%s", out)
	}

	out = mustCLI(t, tagged(t, "example.com/someone/else"), "", "doctor")
	if strings.Contains(out, "out of date") {
		t.Errorf("doctor read another project's tags as forgelore releases:\n%s", out)
	}
}

func TestParseVersionRefusesWhatIsNotARelease(t *testing.T) {
	for _, s := range []string{"dev", "0.2.0", "v0.2", "v0.2.0-rc.1", "v1.x.0"} {
		if _, ok := parseVersion(s); ok {
			t.Errorf("parseVersion(%q) accepted it", s)
		}
	}
	a, _ := parseVersion("v0.10.0")
	b, _ := parseVersion("v0.9.9")
	if !newer(a, b) || newer(b, a) || newer(a, a) {
		t.Error("newer compares versions as strings")
	}
}
