package main

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/forgeprint/forgelore/internal/record"
)

// A record that names a file the project no longer has may be out of date
// (ADR-0031). This finds the names; doctor checks them. Nothing is dropped
// from injection for it: "x.go was removed, use y.go" is a record whose file
// is gone on purpose.

var (
	referenceToken = regexp.MustCompile("`[^`]*`|\\S+")
	referencePath  = regexp.MustCompile(`^[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*/?$`)
	referenceLine  = regexp.MustCompile(`(?::\d+)+$`)
)

// referenceExtensions are the endings that make a bare word with a slash a
// file name. One without, like "input/output", is prose; a backticked one is
// taken as a path whatever its ending.
var referenceExtensions = map[string]bool{
	".go": true, ".mod": true, ".sum": true, ".md": true, ".sh": true,
	".json": true, ".jsonl": true, ".yml": true, ".yaml": true, ".toml": true,
	".txt": true, ".js": true, ".mjs": true, ".ts": true, ".py": true,
	".cs": true, ".csproj": true, ".html": true, ".css": true, ".svg": true,
}

// fileReferences returns the project-relative file names a text mentions, in
// the order it mentions them, each once. Absolute paths, home paths, URLs,
// globs and placeholders are left out: none of them names a file in this
// project as it stands.
func fileReferences(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, tok := range referenceToken.FindAllString(text, -1) {
		quoted := strings.HasPrefix(tok, "`")
		tok = strings.Trim(tok, "`")
		tok = strings.TrimRight(tok, ".,;:)]}\"'")
		tok = strings.TrimLeft(tok, "([{\"'")
		tok = referenceLine.ReplaceAllString(tok, "")
		if tok == "" || strings.Contains(tok, "://") || strings.HasPrefix(tok, ".") {
			continue
		}
		if !referencePath.MatchString(tok) {
			continue
		}
		// A name without a directory is left out: "release.sh" in a
		// sentence means scripts/release.sh as often as a file at the root,
		// and finding which would mean walking the whole tree.
		if !strings.Contains(strings.TrimSuffix(tok, "/"), "/") {
			continue
		}
		if !referenceExtensions[path.Ext(tok)] && !quoted {
			continue
		}
		tok = strings.TrimSuffix(tok, "/")
		if !seen[tok] {
			seen[tok] = true
			out = append(out, tok)
		}
	}
	return out
}

// missingReference is one record and the files it names that are not there.
type missingReference struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Missing []string `json:"missing"`
}

// missingReferences checks every record's file names against the project
// that holds the store.
func missingReferences(storeRoot string, records []*record.Record) []missingReference {
	project := filepath.Dir(storeRoot)
	var out []missingReference
	for _, r := range records {
		if r.SupersededBy != "" {
			continue
		}
		var missing []string
		for _, ref := range fileReferences(r.Title + "\n" + r.Body) {
			if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(ref))); os.IsNotExist(err) {
				missing = append(missing, ref)
			}
		}
		if len(missing) > 0 {
			out = append(out, missingReference{ID: r.ID, Title: r.Title, Missing: missing})
		}
	}
	return out
}
