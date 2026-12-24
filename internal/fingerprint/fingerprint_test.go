package fingerprint

import (
	"regexp"
	"strings"
	"testing"
)

func TestNormalizeCommand(t *testing.T) {
	cases := []struct {
		command string
		want    string
		why     string
	}{
		{"go build ./...", "go", "the verb is dropped with everything else"},
		{"go run .", "go", "so that one compile error is one fingerprint"},
		{"go test ./...", "go", "whichever verb surfaced it"},
		{"dotnet build --nologo", "dotnet", "flags are dropped"},
		{"node app.js", "node", "a file argument is not the tool"},
		{"python test_answer.py", "python", ""},
		{
			"GOFLAGS=-mod=mod GOPROXY=off go build ./...",
			"go",
			"the environment is not part of the error",
		},
		{"npx --yes -p typescript tsc", "tsc", "the wrapper is stepped over, with its flag's value"},
		{"npx tsc --noEmit", "tsc", "a wrapper with no flags"},

		// A package manager is the tool. "npm run build" names a script,
		// and whatever that script invokes is nowhere on the command
		// line, so stepping over npm used to fingerprint under "run" —
		// splitting one error across every script that can provoke it,
		// which is the thing this function exists to prevent.
		{"npm run build", "npm", "a script name is not a tool"},
		{"npm test", "npm", "neither is a subcommand"},
		{"npm ci", "npm", "nor one of npm's own operations"},
		{"yarn build", "yarn", "the same for yarn"},
		{"pnpm -r build", "pnpm", "flags before the subcommand change nothing"},
		{"npm", "npm", "on its own"},

		// Except where the subcommand does name a binary.
		{"pnpm exec tsc --noEmit", "tsc", "exec hands over"},
		{"yarn dlx tsc", "tsc", "so does dlx"},
		{"bun x tsc", "tsc", "and bun's x"},
		{"npm exec -- tsc", "tsc", "the -- separator is dropped as a flag"},
		{"/usr/local/go/bin/go test ./...", "go", "the install location is not part of the error"},
		{`C:\Go\bin\go.exe build ./...`, "go", "the same tool on Windows"},
		{"", "", "nothing to normalise"},
		{"   ", "", "whitespace only"},

		// A chain is reduced to its last link. An agent writes
		// `cd web && npm run build` far more often than it runs a build
		// on its own, and attributing the compiler's diagnostic to `cd`
		// produced a fingerprint that matched nothing — watched happening
		// in a real Claude Code session on 2026-10-06.
		{"cd /x && go build ./...", "go", "the setup is not the tool"},
		{"ls -a && go build ./... 2>&1 | head -40", "go", "the real miss that found this"},
		{"npm run build && go build ./...", "go", "the last link, not the first"},
		{"a || b && c", "c", "whichever separator came last"},
		{"cd web ; npm test", "npm", "a semicolon chains too"},
		{"go build ./... &&", "go", "a trailing separator chains to nothing"},
		{
			`find . -name '*.tmp' -exec rm {} \;`,
			"find",
			"an escaped semicolon is find's argument, not a chain",
		},
		{"cd /x && CGO_ENABLED=0 npx -p typescript tsc", "tsc", "the rest still applies to the last link"},
	}
	for _, c := range cases {
		if got := NormalizeCommand(c.command); got != c.want {
			t.Errorf("NormalizeCommand(%q) = %q, want %q (%s)", c.command, got, c.want, c.why)
		}
	}
}

// TestSumFormat holds the fingerprint to the shape docs/record-format.md
// gives the field: lowercase hex, and the sixteen characters its examples use.
func TestSumFormat(t *testing.T) {
	events := Scan("go build ./...", "./main.go:5:14: undefined: greet\n")
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(events[0].Sum) {
		t.Errorf("fingerprint %q is not sixteen lowercase hex characters", events[0].Sum)
	}
}

// TestSumDependsOnEveryPart guards the join in sum: no two different triples
// may collapse onto one fingerprint because their concatenations happen to
// line up.
func TestSumDependsOnEveryPart(t *testing.T) {
	base := sum("go build", "", "undefined: greet")
	cases := map[string]string{
		"a different command":  sum("go test", "", "undefined: greet"),
		"a different code":     sum("go build", "TS2304", "undefined: greet"),
		"a different message":  sum("go build", "", "undefined: parse"),
		"the parts reshuffled": sum("go", "build", "undefined: greet"),
	}
	for why, got := range cases {
		if got == base {
			t.Errorf("%s produced the same fingerprint %s", why, got)
		}
	}
}

// TestGoPackageHeaderIsIgnored covers the decision that the package a Go error
// was found in does not enter the fingerprint: the fix for "undefined: greet"
// does not depend on which package failed to compile.
func TestGoPackageHeaderIsIgnored(t *testing.T) {
	alpha := Scan("go build ./...", "# alpha\n./main.go:5:14: undefined: greet\n")
	beta := Scan("go build ./...", "# beta\n./main.go:12:14: undefined: greet\n")
	if len(alpha) != 1 || len(beta) != 1 {
		t.Fatalf("got %d and %d events, want 1 each", len(alpha), len(beta))
	}
	if alpha[0].Sum != beta[0].Sum {
		t.Errorf("the package header changed the fingerprint: %s vs %s", alpha[0].Sum, beta[0].Sum)
	}
}

// TestLineEndingsDoNotMatter: the same error captured on Windows and on Unix
// is the same error.
func TestLineEndingsDoNotMatter(t *testing.T) {
	const output = "# alpha\n./main.go:5:14: undefined: greet\n"
	unix := Scan("go build ./...", output)
	windows := Scan("go build ./...", strings.ReplaceAll(output, "\n", "\r\n"))
	if len(unix) != 1 || len(windows) != 1 {
		t.Fatalf("got %d and %d events, want 1 each", len(unix), len(windows))
	}
	if unix[0].Sum != windows[0].Sum {
		t.Errorf("CRLF changed the fingerprint: %s vs %s", unix[0].Sum, windows[0].Sum)
	}
}

// TestNoDiagnostic is the quiet case. A command can fail without printing
// anything this package understands, and then there is nothing to look up.
func TestNoDiagnostic(t *testing.T) {
	cases := map[string]string{
		"empty output":    "",
		"a bare exit":     "exit status 1\n",
		"progress only":   "  Determining projects to restore...\n  All projects are up-to-date for restore.\n",
		"a build summary": "FAIL\nFAIL\talpha\t0.671s\nFAIL\n",
		"a banner":        "Node.js v22.12.0\n",

		// npm prefixes every line of a failure with its own name, and only
		// the code line is kept. These are the lines that must not be: the
		// log path carries a timestamp and would hash differently on every
		// run, and the others say nothing at all.
		"npm's log path":     "npm error A complete log of this run can be found in: /x/_logs/2026-10-06T03_23_50_645Z-debug-0.log\n",
		"npm's blank line":   "npm error\n",
		"npm's continuation": "npm error   npm run\n",
		"a warning":          "warning: this package is deprecated\n",
		"Error inside prose": "The build had an Error somewhere in it\n",

		// The shell matcher asks for the start of the line or a colon in
		// front of the phrase. A sentence has neither, and a sentence
		// about a syntax error is not one.
		"a syntax error inside prose": "that was a syntax error near the top of the file\n",
	}
	for why, output := range cases {
		if got := Scan("go build ./...", output); len(got) != 0 {
			t.Errorf("%s produced %d events, want none: %+v", why, len(got), got)
		}
	}
}

// TestTruncatedTracebackIsNotADiagnostic: a traceback cut off before its
// exception line says where the program was, not what went wrong. Guessing
// from the frames would attach a memory to a workspace path.
func TestTruncatedTracebackIsNotADiagnostic(t *testing.T) {
	output := "Traceback (most recent call last):\n" +
		`  File "/work/app.py", line 2, in <module>` + "\n" +
		"    print(value.appendx(1))\n"
	if got := Scan("python app.py", output); len(got) != 0 {
		t.Errorf("got %d events, want none: %+v", len(got), got)
	}
}

// TestCLIErrorsAreRecognised covers the shapes that have no file and no
// line, and that the extractor was blind to until 2026-10-06.
//
// Every string here was copied from a real failure met while building this
// project, which is also how the gap was found: Forgelore could not record
// the errors of its own build day. Two are in the corpus as captured
// families; the rest cannot be provoked on demand — an expired OAuth
// session, an account a provider has stopped serving — so they are held
// here rather than invented into testdata.
func TestCLIErrorsAreRecognised(t *testing.T) {
	cases := []struct {
		why     string
		output  string
		message string
	}{
		{
			"a package manager's code, with the prose around it dropped",
			"npm error code E403\n" +
				"npm error 403 403 Forbidden - PUT https://registry.npmjs.org/x - spam detection\n" +
				"npm error A complete log of this run can be found in: /x/_logs/2026-10-06T03_23_50_645Z-debug-0.log\n",
			"code E403: spam detection",
		},
		{
			"a one-time password demand",
			"npm error code EOTP\nnpm error This operation requires a one-time password.\n",
			"code EOTP: This operation requires a one-time password",
		},
		{
			"git, which says fatal rather than error",
			"fatal: not a git repository (or any of the parent directories): .git\n",
			"not a git repository (or any of the parent directories): .git",
		},
		{
			"git's other half",
			"error: pathspec 'nope' did not match any file(s) known to git\n",
			"pathspec 'nope' did not match any file(s) known to git",
		},
		{
			"an exception behind a label, with the label dropped",
			"Error authenticating: IneligibleTierError: This client is no longer supported.\n",
			"IneligibleTierError: This client is no longer supported.",
		},
		{
			"a sentence, which is all some tools give",
			"Failed to authenticate: OAuth session expired and could not be refreshed\n",
			"Failed to authenticate: OAuth session expired and could not be refreshed",
		},
	}
	for _, c := range cases {
		got := Scan("x", c.output)
		if len(got) != 1 {
			t.Errorf("%s: got %d events, want 1: %+v", c.why, len(got), got)
			continue
		}
		if got[0].Message != c.message {
			t.Errorf("%s:\n  got  %q\n  want %q", c.why, got[0].Message, c.message)
		}
	}
}

// TestShellSyntaxErrorsAreRecognised: a shell refusing to parse the command
// it was handed. This is the failure an agent causes most easily, since the
// agent writes the command, and the extractor was blind to all of it until
// 2026-10-06 — found while wiring a status line, where the command this
// project's own help recommended was a bashism and /bin/sh answered with the
// first of these.
//
// What sits in front of the phrase is position — the shell's name, the
// script, a line number — and none of it reaches the message. The token the
// shell names does reach it, because it is the only thing separating one of
// these from another.
func TestShellSyntaxErrorsAreRecognised(t *testing.T) {
	cases := []struct {
		why     string
		output  string
		message string
	}{
		{
			"the token it could not place",
			"starting\nprobe.sh: line 2: syntax error near unexpected token `('\n" +
				"probe.sh: line 2: `tee >(cat) | cat'\n",
			"syntax error near unexpected token `('",
		},
		{
			"a block nobody closed",
			"unclosed.sh: line 3: syntax error: unexpected end of file\n",
			"syntax error: unexpected end of file",
		},
		{
			// zsh writes no space before the line number, so fileLineDiag
			// reaches this one first and lands on the same text. Both
			// roads are tested because either changing would be a change.
			"zsh, which arrives through the file-and-line matcher",
			"probe.sh:3: parse error near `\\n'\n",
			"parse error near `\\n'",
		},
		{
			// Not captured: /bin/sh on the machine that made the corpus is
			// bash, and the shells that write it this way were not
			// installed there. The matcher accepts the shape and this case
			// holds it to that; it claims nothing about which shell.
			"capitalised, with the token last",
			"sh: 1: Syntax error: \"(\" unexpected\n",
			"Syntax error: \"(\" unexpected",
		},
	}
	for _, c := range cases {
		got := Scan("sh probe.sh", c.output)
		if len(got) != 1 {
			t.Errorf("%s: got %d events, want 1: %+v", c.why, len(got), got)
			continue
		}
		if got[0].Message != c.message {
			t.Errorf("%s:\n  got  %q\n  want %q", c.why, got[0].Message, c.message)
		}
	}
}

// TestALabelDoesNotChangeTheFingerprint: the same exception reported bare
// and reported behind a caller's label is one error. Keeping the label
// would split it by whoever happened to print it.
func TestALabelDoesNotChangeTheFingerprint(t *testing.T) {
	bare := Scan("gemini", "IneligibleTierError: This client is no longer supported.\n")
	labelled := Scan("gemini", "Error authenticating: IneligibleTierError: This client is no longer supported.\n")
	if len(bare) != 1 || len(labelled) != 1 {
		t.Fatalf("got %d and %d events", len(bare), len(labelled))
	}
	if bare[0].Sum != labelled[0].Sum {
		t.Errorf("%s with a label, %s without", labelled[0].Sum, bare[0].Sum)
	}
}

// TestStackFramesAreNotDiagnostics: a frame carries a file, a line and a
// column, and is still not an error. Only the first token on a line is ever
// read as a position, which is what keeps these out.
func TestStackFramesAreNotDiagnostics(t *testing.T) {
	output := "TypeError: value.compute is not a function\n" +
		`    at Object.<anonymous> (/work/app.js:2:19)` + "\n" +
		"    at Module._compile (node:internal/modules/cjs/loader:1565:14)\n" +
		"\n" +
		"Node.js v22.12.0\n"
	got := Scan("node app.js", output)
	if len(got) != 1 {
		t.Fatalf("got %d events, want 1: %+v", len(got), got)
	}
	if got[0].Message != "TypeError: value.compute is not a function" {
		t.Errorf("got %q", got[0].Message)
	}
}

// TestCodeAttachesToItsOwnError: Node prints the code after the message, and
// it must land on that message rather than on an unrelated later one.
func TestCodeAttachesToItsOwnError(t *testing.T) {
	output := "Error: Cannot find module 'nope'\n" +
		"    at Function._resolveFilename (node:internal/modules/cjs/loader:1249:15)\n" +
		"  code: 'MODULE_NOT_FOUND',\n"
	got := Scan("node app.js", output)
	if len(got) != 1 {
		t.Fatalf("got %d events, want 1: %+v", len(got), got)
	}
	if got[0].Code != "MODULE_NOT_FOUND" {
		t.Errorf("got code %q, want MODULE_NOT_FOUND", got[0].Code)
	}
}

// TestVerbDoesNotSplitAnError is the point of reducing a command to its tool.
// One compile error reaches the user through whichever verb happened to
// invoke the compiler, and a fix recorded under one of them has to be found
// under the others.
func TestVerbDoesNotSplitAnError(t *testing.T) {
	const output = "# alpha\n./main.go:5:14: undefined: greet\n"
	verbs := []string{"go build ./...", "go test ./...", "go run .", "go vet ./..."}

	var first string
	for _, command := range verbs {
		events := Scan(command, output)
		if len(events) != 1 {
			t.Fatalf("%q: got %d events, want 1", command, len(events))
		}
		if first == "" {
			first = events[0].Sum
			continue
		}
		if events[0].Sum != first {
			t.Errorf("%q fingerprinted %s, but %q fingerprinted %s",
				command, events[0].Sum, verbs[0], first)
		}
	}
}

// TestDifferentToolsStaySeparate is the other side of it: the tool itself
// still counts, so two tools that happen to print the same words do not share
// a memory.
func TestDifferentToolsStaySeparate(t *testing.T) {
	const output = "SyntaxError: '(' was never closed\n"
	python := Scan("python app.py", output)
	node := Scan("node app.js", output)
	if len(python) != 1 || len(node) != 1 {
		t.Fatalf("got %d and %d events, want 1 each", len(python), len(node))
	}
	if python[0].Sum == node[0].Sum {
		t.Errorf("python and node share the fingerprint %s", python[0].Sum)
	}
}

// TestNpmErrorsSeparateByReason: npm spends few codes, so a code alone put
// "you cannot publish over a published version" and "this name triggered spam
// detection" under one fingerprint, and the record for one was injected for
// the other (record 01M4Q81J68GYX4527TPS3DWD8N). The reason npm gives after
// the code separates them; the code alone stays on as the fallback, which is
// what every record written before ADR-0030 is keyed on.
func TestNpmErrorsSeparateByReason(t *testing.T) {
	publish := func(version string) string {
		return "npm error code E403\n" +
			"npm error 403 403 Forbidden - PUT https://registry.npmjs.org/forgelore - You cannot publish over the previously published versions: " + version + ".\n" +
			"npm error A complete log of this run can be found in: /x/_logs/2026-10-06T03_23_50_645Z-debug-0.log\n"
	}
	spam := "npm error code E403\n" +
		"npm error 403 403 Forbidden - PUT https://registry.npmjs.org/forgelore-windows-x64 - Package name triggered spam detection; if you believe this is in error, please contact support at https://npmjs.com/support\n"
	notarget := func(spec string) string {
		return "npm error code ETARGET\n" +
			"npm error notarget No matching version found for " + spec + ".\n" +
			"npm error notarget In most cases you or one of your dependencies are requesting\n"
	}

	one := func(output string) Event {
		t.Helper()
		got := Scan("npm publish", output)
		if len(got) != 1 {
			t.Fatalf("got %d events, want 1: %+v", len(got), got)
		}
		return got[0]
	}

	a, b, c := one(publish("0.2.0")), one(publish("0.3.1")), one(spam)
	if a.Sum != b.Sum {
		t.Errorf("the version in the reason changed the fingerprint:\n  %q\n  %q", a.Message, b.Message)
	}
	if a.Sum == c.Sum {
		t.Errorf("two different 403s share a fingerprint: %q", a.Message)
	}
	legacy := sum("npm", "", "code E403")
	if a.Fallback != legacy || c.Fallback != legacy {
		t.Errorf("fallback = %q and %q, want the code-only fingerprint %q", a.Fallback, c.Fallback, legacy)
	}
	if a.Message != "code E403: You cannot publish over the previously published versions: <version>" {
		t.Errorf("message = %q", a.Message)
	}

	if x, y := one(notarget("forgelore@0.2.0")), one(notarget("left-pad@^1.3.0")); x.Sum != y.Sum {
		t.Errorf("the package named in the reason changed the fingerprint:\n  %q\n  %q", x.Message, y.Message)
	}

	if got := Scan("go build", "./main.go:5:14: undefined: greet\n"); len(got) != 1 || got[0].Fallback != "" {
		t.Errorf("an error with nothing to fall back to has a fallback: %+v", got)
	}
}

// TestAChainOffersItsOtherTools: the last link is still the guess, and the
// rest of the chain is what the lookup tries when the guess finds nothing
// (ADR-0034). The first four commands are what agents wrote in the sizing
// runs of 2026-12-24 and in this repository's own sessions; each of them
// used to be keyed on a tool that printed nothing.
func TestAChainOffersItsOtherTools(t *testing.T) {
	cases := []struct {
		command string
		want    string
		why     string
	}{
		{"go test ./... 2>&1 | head -60; git ls-files | head -50", "go", "the failure is piped and something is listed after it"},
		{`go test ./...; echo "exit=$?"`, "go", "the exit status is printed after it"},
		{"go test ./... && echo ok", "go", "the link that never ran"},
		{"go test ./... || true", "go", "a failure that was waved through"},
		{"cd web && npm test ; cd -", "npm", "cd is the last link's, which Sum already has"},
		{"cd web && npm test ; echo done", "npm cd", "nearest the end first, each once"},
		{"(cd web && npm test); echo done", "npm cd", "a subshell's parenthesis is not part of the tool"},
		{"go vet ./... && go test ./...", "", "one tool is one candidate, and Sum already is it"},
		{"go build ./...", "", "no chain, no alternates"},
		{`find . -name '*.tmp' -exec rm {} \;`, "", "an escaped semicolon is still find's argument"},
		{"a; b; c; d; e; f; g", "f e d c", "bounded, because each is a lookup on a path with a deadline"},
	}
	for _, c := range cases {
		if got := strings.Join(chainTools(c.command), " "); got != c.want {
			t.Errorf("chainTools(%q) = %q, want %q (%s)", c.command, got, c.want, c.why)
		}
	}
}

// TestAlternatesLeaveTheFingerprintAlone is the constraint the whole change
// was built around: nothing recorded before it may stop matching, so Sum is
// what it always was and the alternates sit beside it.
func TestAlternatesLeaveTheFingerprintAlone(t *testing.T) {
	const output = "./main.go:5:14: undefined: greet\n"
	plain := Scan("go test ./...", output)
	if len(plain) != 1 || len(plain[0].Alternates) != 0 {
		t.Fatalf("a command that names one tool has alternates: %+v", plain)
	}

	chained := Scan(`go test ./...; echo "exit=$?"`, output)
	if len(chained) != 1 {
		t.Fatalf("got %+v", chained)
	}
	got := chained[0]
	if want := sum("echo", "", got.Message); got.Sum != want {
		t.Errorf("Sum = %s, want the last link's %s: a record keyed on it would stop matching", got.Sum, want)
	}
	if len(got.Alternates) != 1 || got.Alternates[0] != plain[0].Sum {
		t.Errorf("Alternates = %v, want the fingerprint the plain command has, %s", got.Alternates, plain[0].Sum)
	}
	if lookups := got.Lookups(); lookups[0] != got.Sum || lookups[len(lookups)-1] != plain[0].Sum {
		t.Errorf("Lookups = %v, want Sum first and the alternate last", lookups)
	}

	// What is written down is the key the records are under, and only an
	// alternate moves it: a fallback match is still written under Sum, as
	// it was before there were alternates.
	if key := got.Key(plain[0].Sum); key != plain[0].Sum {
		t.Errorf("Key(alternate) = %s, want the alternate", key)
	}
	if key := got.Key(got.Sum); key != got.Sum {
		t.Errorf("Key(Sum) = %s, want Sum", key)
	}
	if key := got.Key(""); key != got.Sum {
		t.Errorf("Key of no match = %s, want Sum", key)
	}

	// An error with a fallback has one under the other tool too.
	npm := "npm error code E403\nnpm error 403 403 Forbidden - PUT https://registry.npmjs.org/x - Package name triggered spam detection\n"
	alone := Scan("npm publish", npm)
	after := Scan("npm publish; echo done", npm)
	if len(alone) != 1 || len(after) != 1 || alone[0].Fallback == "" {
		t.Fatalf("no npm fallback to test with: %+v %+v", alone, after)
	}
	if want := []string{alone[0].Sum, alone[0].Fallback}; strings.Join(after[0].Alternates, " ") != strings.Join(want, " ") {
		t.Errorf("Alternates = %v, want %v", after[0].Alternates, want)
	}
	if key := after[0].Key(after[0].Fallback); key != after[0].Sum {
		t.Errorf("Key(fallback) = %s, want Sum", key)
	}
	// And when it is the other tool's fallback that matched, what is
	// written down is still that tool's specific fingerprint (ADR-0030): a
	// fix proposed under the code alone would be the unspecific record
	// that decision did away with.
	if key := after[0].Key(alone[0].Fallback); key != alone[0].Sum {
		t.Errorf("Key(the alternate's fallback) = %s, want the specific %s", key, alone[0].Sum)
	}

	// A subshell is the one single-link command with an alternate: Sum
	// keeps the parenthesis it always had, and the tool is offered beside it.
	sub := Scan("(go test ./...) 2>&1 | tail -20", output)
	if len(sub) != 1 || sub[0].Sum != sum("(go", "", sub[0].Message) ||
		len(sub[0].Alternates) != 1 || sub[0].Alternates[0] != plain[0].Sum {
		t.Errorf("a subshell: %+v, want Sum under (go and %s beside it", sub, plain[0].Sum)
	}
}
