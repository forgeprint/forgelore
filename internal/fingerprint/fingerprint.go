// Package fingerprint turns a failed command's output into stable identifiers.
//
// A failing tool prints more than one diagnostic per run, and every diagnostic
// carries detail that changes between runs and between machines: absolute
// paths, line and column numbers, stack frames, timings, build durations. Scan
// pulls the diagnostics out of that noise and reduces each one to a
// fingerprint that survives the differences, so the same error met twice — in
// another workspace, on another machine — looks up the same memory.
//
// The rules here are calibrated against testdata/errors, a corpus of real
// output from real failing commands. A rule that cannot be demonstrated on
// that corpus does not belong in this package.
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// An Event is one diagnostic found in a command's output.
type Event struct {
	// Command is the tool that ran, with everything else stripped:
	// "GOFLAGS=-mod=mod GOPROXY=off go build ./..." reduces to "go".
	Command string

	// Code is the tool's own number for the diagnostic, such as CS0103 or
	// TS2345. Tools that do not number their diagnostics leave it empty.
	Code string

	// Message is the diagnostic text with the varying detail removed.
	Message string

	// Sum is the fingerprint: sixteen lowercase hex characters, the form
	// docs/record-format.md gives for the `fingerprint` field.
	Sum string

	// Fallback is a less specific fingerprint for the same error, to look
	// up when Sum matches nothing. It exists for npm, whose code alone was
	// the whole fingerprint before ADR-0030; every record written then is
	// keyed on it. Empty for every other error.
	Fallback string

	// Alternates are the fingerprints this diagnostic has under the other
	// tools the command's chain names, to look up when neither Sum nor
	// Fallback matches anything (ADR-0034). Sum is keyed on the chain's
	// last link, which is a guess; these are the other guesses. Empty when
	// the chain names no other tool, which is every command that is one
	// link and not a subshell.
	Alternates []string

	// alternateKeys says, for each of Alternates, which fingerprint to
	// write down when it is the one that matched. See Key.
	alternateKeys []string
}

// Lookups returns every fingerprint to try for this diagnostic, in the order
// to try them: the first that has records is the answer.
func (e Event) Lookups() []string {
	return append([]string{e.Sum, e.Fallback}, e.Alternates...)
}

// Key returns the fingerprint to write down for this diagnostic once matched
// is the one that found records.
//
// That is Sum, except when an alternate matched. Then Sum is keyed on a tool
// that did not print the diagnostic, and whatever is written under it — a
// ledger line, a proposed fix — would be about an error nobody will meet
// under that key again.
//
// It is the specific fingerprint under the tool that matched, also when what
// matched was that tool's fallback: ADR-0030 keeps the ledger and a proposed
// fix on the specific key, and a chain does not change that.
func (e Event) Key(matched string) string {
	for i, alternate := range e.Alternates {
		if alternate == matched {
			return e.alternateKeys[i]
		}
	}
	return e.Sum
}

// Scan extracts the diagnostics from a command's combined output. The events
// come back in the order they were printed, with exact repeats dropped: a
// tool that prints the same diagnostic twice — MSBuild prints each error
// again in its summary — describes one error, not two.
//
// Output that holds no recognisable diagnostic yields no events. That is the
// quiet case and it is the common one: a command can fail without printing
// anything this package understands, and inventing a fingerprint for an
// unparsed blob would attach memories to noise.
func Scan(command, output string) []Event {
	normalised := NormalizeCommand(command)
	others := chainTools(command)

	var events []Event
	seen := make(map[string]bool)
	for _, d := range extract(output) {
		e := Event{Command: normalised, Code: d.code, Message: d.message}
		e.Sum = sum(e.Command, e.Code, e.Message)
		if d.fallback != "" {
			e.Fallback = sum(e.Command, e.Code, d.fallback)
		}
		for _, tool := range others {
			specific := sum(tool, e.Code, e.Message)
			e.Alternates = append(e.Alternates, specific)
			e.alternateKeys = append(e.alternateKeys, specific)
			if d.fallback != "" {
				e.Alternates = append(e.Alternates, sum(tool, e.Code, d.fallback))
				e.alternateKeys = append(e.alternateKeys, specific)
			}
		}
		if seen[e.Sum] {
			continue
		}
		seen[e.Sum] = true
		events = append(events, e)
	}
	return events
}

// sum hashes the three fields that identify an error. The parts are joined
// with a newline, which none of them can contain, so no two different triples
// can produce the same input string.
//
// Sixteen hex characters is half of a SHA-256. The full digest buys nothing
// here: a fingerprint is a lookup key in one project's index, not a defence
// against someone constructing a collision, and a short key keeps the record
// files readable.
func sum(command, code, message string) string {
	h := sha256.Sum256([]byte(command + "\n" + code + "\n" + message))
	return hex.EncodeToString(h[:8])
}

// splitLines accepts either line ending. The corpus is stored with LF, but
// output captured on Windows arrives with CRLF and must fingerprint the same.
func splitLines(s string) []string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, "\r")
	}
	return lines
}
