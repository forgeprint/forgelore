package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/forgeprint/forgelore/internal/config"
	"github.com/forgeprint/forgelore/internal/record"
	"github.com/forgeprint/forgelore/internal/store"
)

// staleSigns says, without a network call, why this binary may be older than
// what it is looking at. The same mistake happened twice in this repository:
// an old binary on PATH ran every hook, and nobody saw it until a person typed
// --version. doctor is where that should have been visible.
//
// Two kinds of evidence, and neither is proof:
//
//   - The store holds something this binary does not know: a record type, a
//     source, a setting. A newer forgelore probably wrote it. This works in
//     every project.
//   - The project is forgelore itself, and it has a release tag newer than
//     this binary. A tag in any other project says nothing about forgelore,
//     so it is only read here.
func staleSigns(storeRoot, binary string, records []*record.Record, problems []store.Problem, configProblems []config.Problem) []string {
	var signs []string

	unknown := map[string]int{}
	for _, r := range records {
		if !knownType(r.Type) {
			unknown[r.Type]++
		}
	}
	if len(unknown) > 0 {
		names := make([]string, 0, len(unknown))
		n := 0
		for t, c := range unknown {
			names = append(names, t)
			n += c
		}
		sort.Strings(names)
		signs = append(signs, fmt.Sprintf("%d record(s) of a type this binary does not know: %s",
			n, strings.Join(names, ", ")))
	}

	for _, p := range problems {
		var v *record.ValidationError
		if errors.As(p.Err, &v) && v.Field == "source" {
			signs = append(signs, fmt.Sprintf("%s has a source this binary does not know",
				filepath.Base(p.Path)))
		}
	}

	for _, p := range configProblems {
		if strings.HasPrefix(p.Msg, "unknown setting") {
			signs = append(signs, fmt.Sprintf("%s: a setting this binary does not know", p.Path))
		}
	}

	if tag := newerOwnTag(filepath.Dir(storeRoot), binary); tag != "" {
		signs = append(signs, fmt.Sprintf("this is the forgelore repository and %s is tagged here", tag))
	}
	return signs
}

func knownType(t string) bool {
	switch t {
	case record.TypeFix, record.TypeDeadEnd, record.TypeDecision,
		record.TypeCommand, record.TypeNote, record.TypeWork:
		return true
	}
	return false
}

// newerOwnTag returns the newest v* tag in project if project is forgelore's
// own repository and that tag is newer than binary. Anything it cannot
// establish — no git, no go.mod, a development build — returns "".
func newerOwnTag(project, binary string) string {
	have, ok := parseVersion(binary)
	if !ok {
		return ""
	}
	mod, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil || !strings.Contains(string(mod), "module github.com/forgeprint/forgelore\n") {
		return ""
	}
	out, err := exec.Command("git", "-C", project, "tag", "--list", "v*").Output()
	if err != nil {
		return ""
	}
	newest, newestTag := have, ""
	for _, tag := range strings.Fields(string(out)) {
		v, ok := parseVersion(tag)
		if ok && newer(v, newest) {
			newest, newestTag = v, tag
		}
	}
	return newestTag
}

// parseVersion reads vMAJOR.MINOR.PATCH. A prerelease or a development build
// is not a release, and is not compared.
func parseVersion(s string) ([3]int, bool) {
	var v [3]int
	parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
	if !strings.HasPrefix(s, "v") || len(parts) != 3 {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func newer(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}
