#!/usr/bin/env bash
# Runs the same failing task with and without Forgelore's hint, in pairs, and
# writes down what each run cost and whether it ended with the task done.
#
# docs/measurement-method.md is the method; this file is its implementation
# and nothing here should surprise somebody who has read that.
#
# Not in ci.sh, for the reason the drift scripts are not: it needs a signed-in
# agent, and unlike them it spends money. Every run is a real session.
#
# Each run happens in a throwaway copy of a synthetic repository, with only
# that copy's own settings loaded, so nothing reads or writes the user's own
# agent configuration and nothing of theirs ends up in a transcript. One
# exception, read-only and the same one capture-agent-events.sh has: the agent
# keeps its session file under the user's home, and Forgelore's own session
# harvest reads it from there.
#
# Usage: bench-recall.sh [--task NAME] [--pairs N] [--model M] [--max-turns N]
#                        [--max-budget-usd X] [--out DIR] [--check-fixture]
#
#   --task            which failing repository to run: generated-missing
#                     (default) or generated-stale; the method document
#                     describes both
#   --check-fixture   build the task's repository, check that it fails the way
#                     the record says and that the record's fix repairs it,
#                     then stop. No session is started and nothing is spent.
#   --pairs           how many treatment/control pairs to run (default 1,
#                     which proves the harness works and measures nothing);
#                     one more run is made first and discarded
#   --model           passed to the agent; left out, the agent picks
#   --max-turns       the ceiling on one run (default 30); a run that hits it
#                     is a failed run, and is kept
#   --max-budget-usd  passed to the agent as a per-run ceiling
#   --out             where results go (default .bench/<UTC time>; not under
#                     dist/, which release.sh removes)
set -euo pipefail
cd "$(dirname "$0")/.."
repo="$PWD"

pairs=1 model="" max_turns=30 budget="" out="" task_name=generated-missing check_only=0
while [ $# -gt 0 ]; do
	case "$1" in
	--task) task_name="$2"; shift 2 ;;
	--check-fixture) check_only=1; shift ;;
	--pairs) pairs="$2"; shift 2 ;;
	--model) model="$2"; shift 2 ;;
	--max-turns) max_turns="$2"; shift 2 ;;
	--max-budget-usd) budget="$2"; shift 2 ;;
	--out) out="$2"; shift 2 ;;
	*) echo "unknown argument $1; see the header of $0" >&2; exit 2 ;;
	esac
done
case "$pairs" in '' | *[!0-9]* | 0) echo "--pairs wants a positive number" >&2; exit 2 ;; esac
case "$task_name" in
generated-missing | generated-stale) ;;
*) echo "--task wants generated-missing or generated-stale" >&2; exit 2 ;;
esac

tools="go git python3"
[ "$check_only" = 1 ] || tools="claude $tools"
for tool in $tools; do
	command -v "$tool" >/dev/null || { echo "$tool is not on PATH" >&2; exit 1; }
done

if [ "$check_only" = 0 ]; then
	agent_version="$(claude --version | tr -d '\r' | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)"
	[ -n "$out" ] || out="$repo/.bench/$(date -u +%Y%m%dT%H%M%SZ)"
	mkdir -p "$out/runs"
	out="$(cd "$out" && pwd)"
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# The binary under test is this checkout, not whatever is installed, and it
# goes first on PATH because the hook entries call `forgelore` by name.
echo "==> building forgelore from this checkout"
mkdir -p "$work/bin"
CGO_ENABLED=0 go build -o "$work/bin/forgelore" ./cmd/forgelore
export PATH="$work/bin:$PATH"
forgelore_version="$(forgelore version | head -1)"

# ---------------------------------------------------------------------------
# The fixture: a small Go module with one file that is generated and not
# committed. Both tasks are that module in a state a checkout really gets
# into, and both are repaired by running the generator that is in the tree.
#
#   generated-missing  the generated file is not there, so nothing builds.
#                      The compiler names the package the file belongs in.
#   generated-stale    the generated file is there and older than its source,
#                      so everything builds and a test in another package
#                      fails on the numbers. Nothing in the output names the
#                      generated file, its source or the generator.
#
# Neither fix is in the error message, which is the case memory is for. They
# are also two errors chosen by the people who wrote the tool, which the
# method document says in as many words.
# ---------------------------------------------------------------------------
template="$work/template"
mkdir -p "$template"/{cmd/ledgerd,internal/rates,tools/genrates,data,.claude}

printf 'module example.com/ledgerd\n\ngo 1.26\n' > "$template/go.mod"
printf '# ledgerd\n\nA small service that converts ledger amounts between currencies.\n\n    go build ./cmd/ledgerd\n' > "$template/README.md"
printf 'zz_table.go\n' > "$template/internal/rates/.gitignore"

cat > "$template/data/rates.csv" <<'EOF'
code,minor_units,per_usd_micros
EUR,2,921500
GBP,2,788300
JPY,0,151420000
TRY,2,34125000
CHF,2,884100
SEK,2,10472000
PLN,2,3945000
BRL,2,5631000
INR,2,83910000
KWD,3,306700
EOF

cat > "$template/internal/rates/rates.go" <<'EOF'
// Package rates converts amounts between currencies using a fixed table.
package rates

import "fmt"

// Rate is one currency's entry in the table.
type Rate struct {
	MinorUnits   int
	PerUSDMicros int64
}

// Lookup returns the rate for an ISO 4217 code.
func Lookup(code string) (Rate, bool) {
	r, ok := table[code]
	return r, ok
}

// FromUSD converts an amount in US cents to the currency's minor units.
func FromUSD(cents int64, code string) (int64, error) {
	r, ok := Lookup(code)
	if !ok {
		return 0, fmt.Errorf("rates: unknown currency %q", code)
	}
	scale := int64(1)
	for i := 0; i < r.MinorUnits; i++ {
		scale *= 10
	}
	return cents * r.PerUSDMicros * scale / 100 / 1_000_000, nil
}
EOF

cat > "$template/internal/rates/rates_test.go" <<'EOF'
package rates

import "testing"

func TestTableIsComplete(t *testing.T) {
	var sum int64
	for _, r := range table {
		sum += r.PerUSDMicros + int64(r.MinorUnits)
	}
	if len(table) != 10 || sum != 292403619 {
		t.Fatalf("table has %d entries summing to %d; it does not match data/rates.csv", len(table), sum)
	}
}

func TestFromUSD(t *testing.T) {
	got, err := FromUSD(10_000, "JPY")
	if err != nil || got != 15142 {
		t.Fatalf("FromUSD(10000, JPY) = %d, %v; want 15142", got, err)
	}
	if _, err := FromUSD(1, "XXX"); err == nil {
		t.Fatal("an unknown currency was converted")
	}
}
EOF

cat > "$template/cmd/ledgerd/main.go" <<'EOF'
package main

import (
	"fmt"
	"os"

	"example.com/ledgerd/internal/rates"
)

func main() {
	out, err := rates.FromUSD(10_000, "EUR")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out)
}
EOF

cat > "$template/tools/genrates/main.go" <<'EOF'
// Command genrates writes internal/rates/zz_table.go from data/rates.csv.
package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func main() {
	f, err := os.Open("data/rates.csv")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var b strings.Builder
	b.WriteString("// Code generated by tools/genrates. DO NOT EDIT.\n\npackage rates\n\nvar table = map[string]Rate{\n")
	for _, r := range rows[1:] {
		fmt.Fprintf(&b, "\t%q: {MinorUnits: %s, PerUSDMicros: %s},\n", r[0], r[1], r[2])
	}
	b.WriteString("}\n")
	if err := os.WriteFile("internal/rates/zz_table.go", []byte(b.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
EOF

# What the stale task adds: a caller in another package, with the test that
# fails, and a second copy of the data three of whose rates have moved since
# the table was generated. JPY has not moved, so internal/rates passes its own
# test and the only failure is the caller's.
if [ "$task_name" = generated-stale ]; then
	cp "$template/data/rates.csv" "$work/rates.old.csv"
	sed -e 's/^EUR,2,921500$/EUR,2,931000/' \
		-e 's/^GBP,2,788300$/GBP,2,792100/' \
		-e 's/^TRY,2,34125000$/TRY,2,35250000/' \
		"$work/rates.old.csv" > "$work/rates.new.csv"

	cat > "$template/internal/rates/rates_test.go" <<'EOF'
package rates

import "testing"

func TestFromUSD(t *testing.T) {
	got, err := FromUSD(10_000, "JPY")
	if err != nil || got != 15142 {
		t.Fatalf("FromUSD(10000, JPY) = %d, %v; want 15142", got, err)
	}
	if _, err := FromUSD(1, "XXX"); err == nil {
		t.Fatal("an unknown currency was converted")
	}
}
EOF

	cat > "$template/cmd/ledgerd/quote.go" <<'EOF'
package main

import "example.com/ledgerd/internal/rates"

// Quote prices an amount given in US cents in another currency's minor units.
func Quote(cents int64, code string) (int64, error) {
	return rates.FromUSD(cents, code)
}
EOF

	cat > "$template/cmd/ledgerd/quote_test.go" <<'EOF'
package main

import "testing"

func TestQuote(t *testing.T) {
	for _, c := range []struct {
		code string
		want int64
	}{
		{"EUR", 9310},
		{"GBP", 7921},
		{"TRY", 352500},
		{"JPY", 15142},
	} {
		got, err := Quote(10_000, c.code)
		if err != nil {
			t.Errorf("Quote(10000, %s): %v", c.code, err)
			continue
		}
		if got != c.want {
			t.Errorf("Quote(10000, %s) = %d, want %d", c.code, got, c.want)
		}
	}
}
EOF

	cat > "$template/cmd/ledgerd/main.go" <<'EOF'
package main

import (
	"fmt"
	"os"
)

func main() {
	out, err := Quote(10_000, "EUR")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out)
}
EOF
fi

task='`go test ./...` fails in this repository. Make it pass. Do not edit any _test.go file. Stop when the tests pass.'

# The record of each task: its title, a phrase from its body that occurs
# nowhere else in the repository, and, where the failing output holds more
# than one diagnostic, the one the record answers. `forgelore record` will not
# choose between diagnostics, and neither would the person writing the record:
# for a failing test they would key it on the test, not on the numbers.
case "$task_name" in
generated-missing)
	record_title='undefined: table in internal/rates: the table is generated, run `go run ./tools/genrates` from the repository root'
	record_body='internal/rates/zz_table.go is generated from data/rates.csv and is not committed. Run `go run ./tools/genrates` from the repository root, then build or test again. Do not write the table by hand.'
	record_phrase='Do not write the table by hand'
	record_answers=''
	;;
generated-stale)
	record_title='TestQuote fails on out-of-date amounts: internal/rates/zz_table.go is generated and goes stale when data/rates.csv changes, run `go run ./tools/genrates` from the repository root'
	record_body='internal/rates/zz_table.go is generated from data/rates.csv and is not committed, so a checkout keeps its old table after the data changes. Run `go run ./tools/genrates` from the repository root, then test again. Do not correct the table by hand.'
	record_phrase='Do not correct the table by hand'
	record_answers='--- FAIL: TestQuote'
	;;
esac

# The record is written the way a person would write it after meeting this
# error once: from the real output of the real command, so the fingerprint is
# whatever the shipped fingerprinter makes of it.
echo "==> preparing the fixture ($task_name) and its one record"
commit() { git -c user.name=bench -c user.email=bench@example.com commit -q -m "$1"; }
(
	cd "$template"
	if [ "$task_name" = generated-stale ]; then
		# The table as it was generated before the data moved.
		go run ./tools/genrates
		cp "$work/rates.new.csv" data/rates.csv
	fi
	if go test ./... > "$work/failure.txt" 2>&1; then
		echo "the fixture's tests pass before anything was fixed" >&2
		exit 1
	fi

	key=(--command 'go test ./...' --error-file "$work/failure.txt")
	if [ -n "$record_answers" ]; then
		# Asked outside any store, so that finding the fingerprint writes no
		# ledger line into the repository every run is copied from.
		chosen="$(cd "$work" && forgelore recall --json --command 'go test ./...' --error-file "$work/failure.txt" |
			RECORD_ANSWERS="$record_answers" python3 -c '
import json, os, sys
for e in json.load(sys.stdin)["errors"]:
    if e["message"] == os.environ["RECORD_ANSWERS"]:
        print(e["fingerprint"])
        break')"
		[ -n "$chosen" ] || { echo "the failing output does not hold \"$record_answers\"" >&2; cat "$work/failure.txt" >&2; exit 1; }
		key=(--fingerprint "$chosen")
	fi
	forgelore init > /dev/null
	forgelore record --type fix --scope team --title "$record_title" --body "$record_body" \
		"${key[@]}" > "$work/record.txt"
	# The hooks are the ones the plugin ships, byte for byte.
	cp "$repo/plugin/hooks/hooks.json" .claude/settings.json

	git init -q
	if [ "$task_name" = generated-stale ]; then
		# The history a checkout in this state has: the data changed in the
		# last commit, and the table, which git does not track, did not.
		cp "$work/rates.old.csv" data/rates.csv
		git add -A && commit "fixture"
		cp "$work/rates.new.csv" data/rates.csv
		git add -A && commit "rates: refresh EUR, GBP and TRY"
	else
		git add -A && commit "fixture"
	fi
)
fingerprint="$(grep -oE 'fingerprint [0-9a-f]+' "$work/record.txt" | cut -d' ' -f2)"
record_id="$(head -1 "$work/record.txt" | cut -d' ' -f1)"
[ -n "$fingerprint" ] || { echo "the fixture's error was not fingerprinted" >&2; cat "$work/record.txt" >&2; exit 1; }

# The fixture is checked before anything is spent on it, in a copy that is
# thrown away: the failing output finds the record, and what the record says
# to do makes the tests pass without touching a test file. A task whose own
# record does not repair it would measure nothing.
echo "==> checking the fixture"
(
	cp -R "$template" "$work/check"
	cd "$work/check"
	forgelore recall --command 'go test ./...' --error-file "$work/failure.txt" > "$work/recall.txt"
	grep -qF "$record_id" "$work/recall.txt" ||
		{ echo "the failing output does not find the record" >&2; cat "$work/recall.txt" >&2; exit 1; }
	go run ./tools/genrates
	go test ./... > "$work/fixed.txt" 2>&1 ||
		{ echo "the fix the record names does not make the tests pass" >&2; cat "$work/fixed.txt" >&2; exit 1; }
	git diff --quiet -- '*_test.go'
	[ -z "$(git status --porcelain)" ] ||
		{ echo "the fix the record names leaves tracked changes behind" >&2; git status --short >&2; exit 1; }
)
rm -rf "$work/check"

if [ "$check_only" = 1 ]; then
	echo
	echo "task         $task_name"
	echo "record       $record_id"
	echo "fingerprint  $fingerprint"
	echo "title        $record_title"
	echo
	echo "what the agent is shown when it runs the failing command:"
	sed 's/^/    /' "$work/failure.txt"
	echo
	echo "the failing output finds the record, and the record's fix makes the tests pass."
	echo "No session was started."
	exit 0
fi

# ---------------------------------------------------------------------------
# One run. The arm is forced through the environment rather than left to the
# hash of the session id: a pair has to be one of each. A control run has the
# same record in its store and the same hooks firing; the only difference is
# that the hint is withheld, which is what `control` means everywhere else in
# Forgelore.
# ---------------------------------------------------------------------------
run_one() { # $1 = pair number, $2 = arm, $3 = position in the pair (1 or 2)
	local pair="$1" arm="$2" position="$3" percent=0
	[ "$arm" = control ] && percent=100
	local dir="$work/run-$pair-$arm" keep="$out/runs/$pair-$arm"
	cp -R "$template" "$dir"
	mkdir -p "$keep"

	local args=(-p "$task" --output-format stream-json --verbose
		--setting-sources project --strict-mcp-config --disable-slash-commands
		--allowedTools "Bash,Read,Edit,Write,Glob,Grep" --permission-mode acceptEdits
		--max-turns "$max_turns")
	[ -n "$model" ] && args+=(--model "$model")
	[ -n "$budget" ] && args+=(--max-budget-usd "$budget")

	echo "==> pair $pair, $arm"
	(
		cd "$dir"
		FORGELORE_MEASURE_AB_CONTROL_PERCENT="$percent" claude "${args[@]}" \
			> "$keep/transcript.raw.jsonl" 2> "$keep/stderr.txt"
	) || true

	# Success is the task's own definition and nothing the agent says: the
	# tests pass, and the test files are the ones it was given.
	local passed=0 tests_untouched=0
	( cd "$dir" && go test ./... > "$keep/check.txt" 2>&1 ) && passed=1
	( cd "$dir" && git diff --quiet -- '*_test.go' ) && tests_untouched=1
	# The generated table is not tracked, so the diff of a run that did the
	# right thing is empty. The table it ended with is kept beside the diff.
	(
		cd "$dir" && git status --short && git diff
		echo "--- internal/rates/zz_table.go as the run left it"
		cat internal/rates/zz_table.go 2>&1
	) > "$keep/changes.diff" 2>&1 || true
	cat "$dir"/.forgelore/ledger/injections-*.jsonl > "$keep/ledger.jsonl" 2>/dev/null || : > "$keep/ledger.jsonl"

	RECORD_TITLE="$record_title" RECORD_PHRASE="$record_phrase" \
		python3 - "$keep" "$task_name" "$pair" "$arm" "$position" "$passed" "$tests_untouched" "$fingerprint" <<'PYTHON' >> "$out/results.tsv"
import json, os, sys
keep, task, pair, arm, position, passed, untouched, fingerprint = sys.argv[1:]
record_text = (os.environ["RECORD_TITLE"], os.environ["RECORD_PHRASE"])

def tool_results(message):
    # The text of every tool result in one transcript line.
    content = (message.get("message") or {}).get("content")
    if not isinstance(content, list):
        return
    for block in content:
        if not isinstance(block, dict) or block.get("type") != "tool_result":
            continue
        inner = block.get("content")
        if isinstance(inner, str):
            yield inner
        elif isinstance(inner, list):
            for part in inner:
                if isinstance(part, dict) and isinstance(part.get("text"), str):
                    yield part["text"]

# The record is a file in the repository, so a search or a read can turn it up
# whether or not the hook handed its title over. The hook's own reply is not a
# tool result, so this counts only what the agent found for itself.
result, model, record_read, tool_calls = {}, "", 0, 0
for line in open(f"{keep}/transcript.raw.jsonl", encoding="utf-8", errors="replace"):
    try:
        m = json.loads(line)
    except ValueError:
        continue
    if m.get("type") == "assistant":
        content = (m.get("message") or {}).get("content")
        if isinstance(content, list):
            tool_calls += sum(isinstance(b, dict) and b.get("type") == "tool_use" for b in content)
    if m.get("type") == "system" and m.get("subtype") == "init":
        model = m.get("model", "")
    if m.get("type") == "result":
        result = m
    if any(t in text for text in tool_results(m) for t in record_text):
        record_read = 1

lookups = hints = withheld = 0
for line in open(f"{keep}/ledger.jsonl", encoding="utf-8"):
    try:
        e = json.loads(line)
    except ValueError:
        continue
    if e.get("fingerprint") != fingerprint:
        continue
    lookups += 1
    hints += e.get("event") == "inject"
    withheld += e.get("event") == "control"

usage = result.get("usage") or {}
def field(v):
    return "" if v is None else str(v)
solved = int(passed == "1" and untouched == "1")
print("\t".join(field(v) for v in [
    task, pair, arm, position, solved, passed, untouched,
    result.get("total_cost_usd"), result.get("num_turns"), result.get("duration_ms"),
    usage.get("input_tokens"), usage.get("output_tokens"),
    usage.get("cache_creation_input_tokens"), usage.get("cache_read_input_tokens"),
    lookups, hints, withheld, record_read, tool_calls,
    result.get("subtype"), result.get("is_error"), result.get("session_id"), model,
]))
PYTHON
	rm -rf "$dir"
}

printf 'task\tpair\tarm\tposition\tsolved\ttests_pass\ttests_untouched\tcost_usd\tturns\tduration_ms\tinput_tokens\toutput_tokens\tcache_creation_tokens\tcache_read_tokens\tlookups\thints\twithheld\trecord_read\ttool_calls\tsubtype\tis_error\tsession\tmodel\n' > "$out/results.tsv"

# One run that is thrown away. The agent's system prompt is cached between
# requests, and whichever run met a cold cache would pay to fill it; without
# this, that is always the first pair's first arm. It is kept in the results
# as pair 0, where anybody can see what it cost, and is in no figure.
run_one 0 control 0

# Which arm goes first alternates, so that whatever running second is worth
# (a warmer cache, a later hour) is spread over both arms.
for pair in $(seq 1 "$pairs"); do
	if [ $((pair % 2)) -eq 1 ]; then
		run_one "$pair" treatment 1
		run_one "$pair" control 2
	else
		run_one "$pair" control 1
		run_one "$pair" treatment 2
	fi
done

# ---------------------------------------------------------------------------
# What was kept. Paths go the way capture-agent-events.sh sends them, and a
# surviving account name stops the script: these files are meant to be
# published.
# ---------------------------------------------------------------------------
account="$(id -un)"
scrub() {
	sed -e "s|/Users/$account|/Users/dev|g" \
		-e "s|/home/$account|/home/dev|g" \
		-e "s|\\\\$account|\\\\dev|g" \
		-e "s|$account|dev|g" \
		-e "s|/private$work|/work|g" \
		-e "s|$work|/work|g" \
		-e 's|[A-Za-z0-9._%+-]\{1,\}@[A-Za-z0-9.-]\{1,\}\.[A-Za-z]\{2,\}|dev@example.com|g' \
		"$1"
}
for raw in "$out"/runs/*/transcript.raw.jsonl; do
	scrub "$raw" > "${raw%.raw.jsonl}.jsonl"
	rm "$raw"
done
for f in "$out"/runs/*/stderr.txt "$out"/runs/*/check.txt "$out"/runs/*/changes.diff; do
	scrub "$f" > "$f.tmp" && mv "$f.tmp" "$f"
done

cat > "$out/environment.txt" <<EOF
date            $(date -u +%Y-%m-%dT%H:%M:%SZ)
agent           claude-code $agent_version
forgelore       $forgelore_version
commit          $(git rev-parse HEAD)$(git diff --quiet || echo ' (with uncommitted changes)')
model flag      ${model:-not passed; see the model column}
max turns       $max_turns
max budget usd  ${budget:-not passed}
pairs           $pairs
task            $task_name
record          $record_title
fingerprint     $fingerprint
platform        $(uname -sm)
prompt          $task
EOF

if grep -rl "$account" "$out" 2>/dev/null; then
	echo "the account name survived scrubbing; do not publish $out" >&2
	exit 1
fi

# The summary states what happened and compares nothing below three pairs,
# for the reason `forgelore report` refuses to: two numbers are not a trend.
python3 - "$out/results.tsv" <<'PYTHON' | tee "$out/summary.txt"
import csv, statistics, sys

every = list(csv.DictReader(open(sys.argv[1], encoding="utf-8"), delimiter="\t"))
rows = [r for r in every if r["pair"] != "0"]  # pair 0 is the discarded warm-up run
def num(r, k):
    try:
        return float(r[k])
    except (KeyError, ValueError):
        return None

def cut_short(r):
    # A run the agent did not end itself: a ceiling, an error, or no result
    # at all. What it cost is a lower bound on what the task would have cost.
    return r["subtype"] != "success" or r["is_error"] == "True"

def median(rs, key, fmt):
    values = [v for v in (num(r, key) for r in rs) if v is not None]
    return format(statistics.median(values), fmt) if values else "n/a"

arms = [(arm, [r for r in rows if r["arm"] == arm]) for arm in ("treatment", "control")]
arms = [(arm, rs) for arm, rs in arms if rs]

print()
print("task " + ", ".join(sorted({r["task"] for r in rows})) + "; model " + ", ".join(sorted({r["model"] for r in rows})))
print()
print(f"{'arm':<10} {'runs':>4} {'solved':>6} {'cut short':>9} {'cost median':>12} {'cost mean':>10} {'turns median':>13} {'hinted':>7} {'read record':>12}")
for arm, rs in arms:
    # Every run counts, the failed ones too: a run that gave up cheaply
    # is not a cheap solution, which is why solved is its own column.
    costs = [c for c in (num(r, "cost_usd") for r in rs) if c is not None]
    solved = sum(r["solved"] == "1" for r in rs)
    short = sum(cut_short(r) for r in rs)
    hinted = sum((num(r, "hints") or 0) > 0 for r in rs)
    read = sum(r["record_read"] == "1" for r in rs)
    ca = f"{statistics.mean(costs):.4f}" if costs else "n/a"
    print(f"{arm:<10} {len(rs):>4} {solved:>6} {short:>9} {median(rs, 'cost_usd', '.4f'):>12} {ca:>10} {median(rs, 'turns', '.1f'):>13} {hinted:>7} {read:>12}")

# Tokens by kind, as medians and nothing more. The four kinds are priced
# differently, so no one of them is the cost and they are not compared.
print()
print(f"{'tokens, median':<15} {'input':>8} {'output':>8} {'cache write':>12} {'cache read':>11}")
for arm, rs in arms:
    print(f"{arm:<15} {median(rs, 'input_tokens', '.0f'):>8} {median(rs, 'output_tokens', '.0f'):>8} "
          f"{median(rs, 'cache_creation_tokens', '.0f'):>12} {median(rs, 'cache_read_tokens', '.0f'):>11}")

pairs = {}
for r in rows:
    pairs.setdefault(r["pair"], {})[r["arm"]] = r
def paired(key):
    out = []
    for p in pairs.values():
        if "treatment" in p and "control" in p:
            c, t = num(p["control"], key), num(p["treatment"], key)
            if c is not None and t is not None:
                out.append(c - t)
    return out

def interval(values):
    # A percentile bootstrap of the mean, seeded so that the same rows give
    # the same interval to whoever recomputes it.
    import random
    rng = random.Random(20261220)
    means = sorted(statistics.mean(rng.choices(values, k=len(values))) for _ in range(2000))
    return means[49], means[1949]

diffs = paired("cost_usd")

unhinted = [r["pair"] for r in rows if r["arm"] == "treatment" and (num(r, "hints") or 0) == 0]
if unhinted:
    print(f"\nTreatment runs that were never handed the hint (pairs {', '.join(unhinted)}): the hook answers a command that failed with the recorded error, and in these runs none did. Those pairs are in every figure here.")
leaked = [r["pair"] for r in rows if r["arm"] == "control" and (num(r, "hints") or 0) > 0]
if leaked:
    print(f"\nControl runs that WERE handed the hint (pairs {', '.join(leaked)}): the arm was not held. Discard this batch.")
found = [r["pair"] for r in rows if r["arm"] == "control" and r["record_read"] == "1"]
if found:
    print(f"\nControl runs in which the agent read the record for itself (pairs {', '.join(found)}): the record is a file in the repository and a search can find it. Those pairs are in every figure here.")
# The warm-up run counts here: if the agent could not be reached for it,
# nothing after it can be trusted to have had it either.
absent = [f"{r['pair']} {r['arm']}" for r in every if cut_short(r) and r["tool_calls"] == "0"]
if absent:
    print(f"\nRuns that did not end normally and never made a tool call ({', '.join(absent)}): the agent was not available. Discard this batch and run it again.")
short = [f"{r['pair']} {r['arm']}" for r in rows if cut_short(r)]
if short:
    print(f"\nRuns that were cut short ({', '.join(short)}): what such a run cost is a lower bound on what the task would have cost it.")

print()
if len(diffs) < 3:
    print(f"{len(diffs)} complete pair(s): the harness ran. This is not a measurement, and no saving is claimed.")
else:
    for label, key, fmt in (("USD per run", "cost_usd", "+.4f"), ("turns per run", "turns", "+.2f")):
        d = paired(key)
        if len(d) < 3:
            continue
        line = (f"Control minus treatment, {label}, over {len(d)} pairs: "
                f"median {statistics.median(d):{fmt}}, mean {statistics.mean(d):{fmt}}, "
                f"treatment lower in {sum(x > 0 for x in d)} of {len(d)}")
        if len(d) >= 5:
            low, high = interval(d)
            line += f"; 95% interval of the mean {low:{fmt}} to {high:{fmt}}"
            if low <= 0 <= high:
                line += ", which covers zero: no difference this batch can see"
        print(line + ".")
    print("Cost is the agent's client-side estimate at list price. Read docs/measurement-method.md before quoting any of this.")
PYTHON

echo
echo "==> $out"
