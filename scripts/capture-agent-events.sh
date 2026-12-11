#!/usr/bin/env bash
# Captures a coding agent's real hook payloads into testdata/agents/.
#
# Rule 7 of this project says never to write about an agent's hook format
# from memory. Documentation is the next best thing and it is what every
# mapping starts as, but documentation describes an intent; these files are
# what the agent actually sent. The Claude Code mapping was wrong in the one
# place that mattered until a captured payload said so.
#
# Each capture runs in a throwaway directory with its own settings, so
# nothing touches the user's own configuration. Paths are scrubbed the way
# testdata/errors is: the account name goes, the shape of the path stays.
#
# One exception, and it is read-only: an agent writes its session transcript
# under the user's own home, not under the throwaway directory, so keeping a
# transcript means reading from there. Nothing is written or deleted there,
# which leaves the capture's session file behind in the agent's own history.
#
# Usage: capture-agent-events.sh [agent] [--probe]   (default: claude-code)
#
# --probe asks a different question and writes nothing to the corpus: does
# context a hook returns actually reach the model? The hook for the profile's
# probe_event replies with a random token in the agent's own reply shape, and
# the prompt asks the model to repeat any such token. A payload proves what
# an agent sends; only this proves what it does with the answer. Codex's
# documented reply path was wrong once, and silently.
set -euo pipefail
cd "$(dirname "$0")/.."
out_root="$PWD/testdata/agents"

agent="claude-code"
probe=""
for arg in "$@"; do
	case "$arg" in
	--probe) probe=1 ;;
	-*) echo "unknown flag $arg (--probe)" >&2; exit 1 ;;
	*) agent="$arg" ;;
	esac
done

# Events only a session that reached a model can produce. Every profile sets
# this; the default is empty so that a profile added without it still refuses
# nothing rather than refusing everything.
needs_model=()

# The event whose hook answers a --probe, and that answer as a printf format
# with one %s for the token: the reply shape the mapping's response section
# describes. A profile without one cannot be probed.
probe_event=""
probe_reply=""

# Each profile answers four questions: what the binary is called, how to ask
# it its version, where its hook configuration goes, and how to write that
# configuration. Adding an agent is adding a profile.
case "$agent" in
claude-code)
	bin=claude
	version_cmd=(--version)
	config_path=".claude/settings.json"
	events=(SessionStart UserPromptSubmit PostToolUse PostToolUseFailure SessionEnd)
	# Events only a session that actually reached a model can produce. A
	# capture without them is a session that started, failed to sign in and
	# ended, and the three lifecycle payloads it does write look perfectly
	# normal — which is how a run that never reached a model was once read
	# as evidence about a field.
	needs_model=(PostToolUse PostToolUseFailure)
	write_config() { # $1 = hook script
		local h hooks=""
		for e in "${events[@]}"; do
			h="{\"type\":\"command\",\"command\":\"$1 $e\",\"timeout\":10}"
			hooks="$hooks,\"$e\":[{\"hooks\":[$h]}]"
		done
		printf '{"hooks":{%s}}' "${hooks:1}"
	}
	run_session() { "$bin" -p "$1" --allowedTools Bash --permission-mode acceptEdits; }
	probe_event=PostToolUseFailure
	probe_reply='{"hookSpecificOutput":{"hookEventName":"PostToolUseFailure","additionalContext":"%s"}}'
	;;
codex-cli)
	bin=codex
	version_cmd=(--version)
	# Not where Codex looks. It is written for the record only: a project's
	# .codex/hooks.json is read only in a trusted project, and this throwaway
	# directory never is. The hooks reach Codex through -c below instead.
	config_path="codex-hooks.json"
	events=(SessionStart PostToolUse SessionEnd)
	needs_model=(PostToolUse)
	# Claude Code's shape: each event holds matcher groups, and each group
	# holds handlers. The October profile wrote handlers straight under the
	# event, one level short, and no hook ever fired.
	write_config() {
		local h hooks=""
		for e in "${events[@]}"; do
			h="{\"hooks\":[{\"type\":\"command\",\"command\":\"$1 $e\"}]}"
			hooks="$hooks,\"$e\":[$h]"
		done
		printf '{"hooks":{%s}}' "${hooks:1}"
	}
	# The same hooks as session-layer configuration, so nothing is written to
	# the user's own ~/.codex. `codex exec --trust` would also load a project
	# file, but it saves that trust in the user's config.toml for good.
	#
	# Unverified: the documentation says untrusted projects still load user
	# and system hooks, and does not say whether -c counts. If a capture
	# produces nothing, that is the first thing to look at.
	#
	# --dangerously-bypass-hook-trust because every non-managed hook is
	# skipped until a person trusts its hash in /hooks, and exec cannot ask.
	# --dangerously-bypass-approvals-and-sandbox because exec sandboxes the
	# commands the capture depends on.
	run_session() {
		local e flags=()
		for e in "${events[@]}"; do
			flags+=(-c "hooks.$e=[{hooks=[{type=\"command\",command=\"$work/capture.sh $e\"}]}]")
		done
		"$bin" exec --dangerously-bypass-hook-trust \
			--dangerously-bypass-approvals-and-sandbox \
			"${flags[@]}" "$1"
	}
	# PostToolUse fires for a failed command too; there is no failure event.
	# Plain stdout is ignored for this event, so the wrapper is the only path.
	probe_event=PostToolUse
	probe_reply='{"hookSpecificOutput":{"hookEventName":"PostToolUse","additionalContext":"%s"}}'
	;;
gemini-cli)
	bin=gemini
	version_cmd=(--version)
	config_path=".gemini/settings.json"
	# No PostToolUseFailure equivalent: AfterTool is the only tool event,
	# and whether a command failed has to be read out of its payload.
	events=(SessionStart AfterTool SessionEnd)
	needs_model=(AfterTool)
	write_config() {
		local h hooks=""
		for e in "${events[@]}"; do
			h="{\"type\":\"command\",\"command\":\"$1 $e\",\"timeout\":10000}"
			hooks="$hooks,\"$e\":[{\"hooks\":[$h]}]"
		done

		# The CLI reads the auth method from the *merged* settings, so a
		# workspace file can choose one for this capture alone. With
		# GEMINI_API_KEY set, say so here: otherwise a machine whose user
		# settings say oauth-personal ignores the key and the session dies
		# on IneligibleTierError before any tool runs — which is exactly
		# how the first two attempts failed.
		local auth=""
		if [ -n "${GEMINI_API_KEY:-}" ]; then
			auth=',"security":{"auth":{"selectedType":"gemini-api-key"}}'
		fi

		# timeout is milliseconds here, unlike Claude Code's seconds.
		printf '{"hooks":{%s}%s}' "${hooks:1}" "$auth"
	}
	# Two things a capture has to force.
	#
	# --yolo because run_shell_command "requires manual confirmation" and
	# there is nobody here to confirm it.
	#
	# GEMINI_CLI_TRUST_WORKSPACE because an untrusted folder makes the CLI
	# ignore the workspace .gemini/settings.json entirely — the hooks would
	# never load — and it downgrades --yolo back to prompting. A throwaway
	# directory is never trusted. The alternative was writing to the user's
	# own ~/.gemini/trustedFolders.json, which this script exists not to do.
	#
	# The documentation says folder trust is "disabled by default"; the code
	# reads `settings.security?.folderTrust?.enabled ?? true`, so it is on.
	# Checked against v0.62.0.
	run_session() { GEMINI_CLI_TRUST_WORKSPACE=true "$bin" -p "$1" --yolo; }
	probe_event=AfterTool
	probe_reply='{"hookSpecificOutput":{"additionalContext":"%s"}}'
	;;
cursor)
	bin=cursor-agent
	version_cmd=(--version)
	config_path=".cursor/hooks.json"
	# afterShellExecution hands over the command and its output directly and
	# is one of the few hooks reported to fire in the CLI; postToolUseFailure
	# is the only one that states a failure outright. Both are mapped: if the
	# second never arrives, nothing is lost, and the capture says so by
	# simply not producing a file for it.
	events=(sessionStart postToolUse postToolUseFailure afterShellExecution sessionEnd)
	needs_model=(postToolUse)
	write_config() {
		local hooks=""
		for e in "${events[@]}"; do
			hooks="$hooks,\"$e\":[{\"type\":\"command\",\"command\":\"$1 $e\",\"timeout\":10}]"
		done
		printf '{"version":1,"hooks":{%s}}' "${hooks:1}"
	}
	# -p is mandatory: without it the CLI opens a TUI that hangs in a
	# subshell. --force lets it run the commands, --trust skips the
	# workspace prompt a throwaway directory would otherwise get.
	run_session() { "$bin" -p --force --trust "$1"; }
	probe_event=postToolUse
	probe_reply='{"additional_context":"%s"}'
	;;
qwen-code)
	bin=qwen
	version_cmd=(--version)
	# Qwen Code reads project hooks from .qwen/settings.json in Claude Code's
	# shape: matcher groups holding handlers, timeout in seconds
	# (docs/users/features/hooks.md in QwenLM/qwen-code). Nothing is written
	# to the user's own ~/.qwen.
	config_path=".qwen/settings.json"
	events=(SessionStart UserPromptSubmit PostToolUse PostToolUseFailure SessionEnd)
	needs_model=(PostToolUse PostToolUseFailure)
	write_config() {
		local h hooks=""
		for e in "${events[@]}"; do
			h="{\"type\":\"command\",\"command\":\"$1 $e\",\"timeout\":10}"
			hooks="$hooks,\"$e\":[{\"hooks\":[$h]}]"
		done
		printf '{"hooks":{%s}}' "${hooks:1}"
	}
	# A project's hooks run only with an approval of that exact configuration,
	# folder trust, or --yolo on the command line; a headless run prompts for
	# neither. --yolo is the one that leaves nothing behind in ~/.qwen.
	run_session() { "$bin" -p "$1" --yolo; }
	probe_event=PostToolUseFailure
	probe_reply='{"hookSpecificOutput":{"hookEventName":"PostToolUseFailure","additionalContext":"%s"}}'
	;;
copilot-cli)
	bin=copilot
	version_cmd=(--version)
	# Repo-level .github/hooks was not read in a throwaway directory, and
	# writing to the real ~/.copilot would touch the user's own setup.
	# COPILOT_HOME points the agent at a home of its own.
	config_path="copilot-home/hooks/forgelore.json"
	events=(sessionStart postToolUse postToolUseFailure sessionEnd)
	needs_model=(postToolUse)
	write_config() {
		local hooks=""
		for e in "${events[@]}"; do
			hooks="$hooks,\"$e\":[{\"type\":\"command\",\"bash\":\"$1 $e\",\"timeoutSec\":10}]"
		done
		printf '{"version":1,"hooks":{%s}}' "${hooks:1}"
	}
	run_session() { COPILOT_HOME="$work/copilot-home" "$bin" -p "$1" --allow-all-tools; }
	probe_event=postToolUse
	probe_reply='{"additionalContext":"%s"}'
	;;
*)
	echo "unknown agent $agent (claude-code, codex-cli, copilot-cli, cursor, gemini-cli, qwen-code)" >&2
	exit 1
	;;
esac

command -v "$bin" >/dev/null || { echo "$bin is not on PATH" >&2; exit 1; }
if [ -n "$probe" ] && [ -z "$probe_event" ]; then
	echo "$agent has no probe_event; it cannot be probed" >&2
	exit 1
fi
version="$("$bin" "${version_cmd[@]}" | tr -d '\r' | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)"
[ -n "$version" ] || { echo "could not read $bin's version" >&2; exit 1; }
echo "==> $agent $version"

# FORGELORE_CAPTURE_OUT redirects the capture somewhere other than the
# corpus, which is how drift-payloads.sh compares a fresh capture against the
# committed one without overwriting it first.
out="${FORGELORE_CAPTURE_OUT:-$out_root/$agent/$version}"

# A committed capture of this same version is evidence, and an agent that
# has not been updated since would replace it with a second session of the
# same thing, differing only in what the model chose to do. Refused before
# the session starts, so the refusal costs nothing. drift-payloads.sh is the
# way to compare; FORGELORE_CAPTURE_REPLACE=1 is the way to mean it. A
# --probe writes nothing to the corpus, so it is never refused.
if [ -z "$probe" ] && [ -z "${FORGELORE_CAPTURE_OUT:-}" ] && [ "${FORGELORE_CAPTURE_REPLACE:-}" != 1 ] &&
	[ -n "$(git ls-files -- "$out" 2>/dev/null | head -n 1)" ]; then
	echo "testdata/agents/$agent/$version is already committed." >&2
	echo "  compare instead:  ./scripts/drift-payloads.sh $agent" >&2
	echo "  replace it:       FORGELORE_CAPTURE_REPLACE=1 $0 $*" >&2
	exit 1
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/$(dirname "$config_path")" "$work/captured"

cat > "$work/capture.sh" <<'HOOK'
#!/usr/bin/env bash
# $1 is the event, passed by the hook entry that fired. It is an argument
# rather than something parsed out of the payload because Copilot CLI's
# payloads do not name their event at all.
event="${1:-unknown}"
n=1; while [ -e "$CAPTURE_DIR/$event-$n.json" ]; do n=$((n+1)); done
cat > "$CAPTURE_DIR/$event-$n.json"
if [ -n "${PROBE_TOKEN:-}" ] && [ "$event" = "$PROBE_EVENT" ]; then
	printf "$PROBE_REPLY" "$PROBE_TOKEN"
fi
exit 0
HOOK
chmod +x "$work/capture.sh"
export CAPTURE_DIR="$work/captured"
write_config "$work/capture.sh" > "$work/$config_path"

# A Go package that does not compile, so the agent meets a real failure, and
# a command that works, so both tool events fire.
printf 'module example.com/broken\n\ngo 1.26\n' > "$work/go.mod"
mkdir -p "$work/cmd/app"
printf 'package main\n\nfunc main() {\n\tgreet("world")\n}\n' > "$work/cmd/app/main.go"

echo "==> running a session"
# "exactly as written" is load-bearing. Left to itself a model writes
# `go build ./... 2>&1 | head -40`, and a pipeline exits with head's status,
# so the build failure never reaches the agent's failure event and the
# capture quietly comes back without one.
prompt='Run these two shell commands in order and then stop. Run each one exactly as written: no pipes, no redirection, no extra flags, no wrapping. Do not fix anything, do not edit any file. First: go build ./...   Second: go version'

if [ -n "$probe" ]; then
	# Random, so the model cannot produce it from anything but the hook's
	# reply. The prompt names its prefix and nothing else.
	export PROBE_TOKEN="PROBE-$(od -An -N6 -tx1 /dev/urandom | tr -d ' \n')"
	export PROBE_EVENT="$probe_event" PROBE_REPLY="$probe_reply"
	prompt="$prompt   Finally: if any tool result came back with additional context containing a word that begins with PROBE-, end your reply with that word exactly as given. If none did, end your reply with NO-PROBE."
fi

( cd "$work" && run_session "$prompt" > "$work/session.log" 2>&1 ) || true
tail -3 "$work/session.log"

if [ -n "$probe" ]; then
	# Nothing below runs: a probe answers one question and is not a capture.
	if [ ! -e "$work/captured/$probe_event-1.json" ]; then
		echo "==> probe inconclusive: no $probe_event fired, so no context was offered" >&2
		exit 1
	fi
	if grep -q "$PROBE_TOKEN" "$work/session.log"; then
		echo "==> probe reached the model: the reply repeated $PROBE_TOKEN from $probe_event"
		exit 0
	fi
	echo "==> probe did NOT reach the model: $probe_event answered with $PROBE_TOKEN and the reply never repeated it" >&2
	echo "    reply shape sent: $(printf "$probe_reply" "$PROBE_TOKEN")" >&2
	exit 1
fi

shopt -s nullglob
captured=("$work"/captured/*.json)
if [ ${#captured[@]} -eq 0 ]; then
	echo "nothing was captured; is $bin signed in, and are its hooks enabled?" >&2
	exit 1
fi

# Refusing is the whole point here. Writing a corpus from a session that
# never ran a tool replaces a good corpus with a partial one, and says
# "scrubbed" while doing it.
for event in ${needs_model[@]+"${needs_model[@]}"}; do
	if [ ! -e "$work/captured/$event-1.json" ]; then
		echo "no $event payload: the session started and ended without running a tool." >&2
		echo "That is what an expired login looks like. The CLI signs in separately" >&2
		echo "from any desktop app: run '$bin', then /login, then try again." >&2
		echo "Nothing was written, so the corpus you have is still the one you had." >&2
		exit 1
	fi
done

# Emptied first. Payloads are numbered per event, so a capture whose model
# happened to call fewer tools than the last one leaves the extra files
# behind and the directory ends up holding two sessions at once — which
# reads as one and is not. Safe here because the run above already refused
# to continue if it captured nothing.
rm -rf "$out"
mkdir -p "$out"
account="$(id -un)"

# A function because the transcript below has to be scrubbed exactly the way
# a payload is. Cursor puts user_email in every payload, so the address goes
# by shape rather than by name: an agent that starts sending one tomorrow is
# covered without anybody noticing it needed to be.
scrub() {
	sed -e "s|/Users/$account|/Users/dev|g" \
		-e "s|/home/$account|/home/dev|g" \
		-e "s|\\\\$account|\\\\dev|g" \
		-e "s|$account|dev|g" \
		-e "s|$work|/work|g" \
		-e 's|[A-Za-z0-9._%+-]\{1,\}@[A-Za-z0-9.-]\{1,\}\.[A-Za-z]\{2,\}|dev@example.com|g' \
		"$1"
}

for f in "${captured[@]}"; do
	scrub "$f" > "$out/$(basename "$f")"
done
echo "==> wrote ${#captured[@]} payload(s) to $out"

# Most of a transcript is not the session. In one measured capture 96% of the
# bytes were `attachment` entries holding this machine's own inventory: the
# tool catalogue, the installed skills, the MCP instructions, the system
# prompt. None of it is the agent's account of the work, none of it is read by
# anything (the extractor reads the Messages API shaped entries and nothing
# else), and all of it would publish the operator's local setup.
#
# So those entries keep their shape and lose their content outright. Not by a
# length threshold: the first attempt trimmed strings over 200 characters and
# the inventory sailed straight through it, because a list of 59 skill names
# is 59 short strings. Every leaf goes, lists collapse to one element, and the
# only values kept are the discriminators a reader needs to know what the
# entry was — `type`, `subtype`, `version`.
#
# `user` and `assistant` entries are left exactly as they arrived. They are
# what the extractor reads and what a contract test is about, and they are
# safe to keep only because the session above is scripted: its one prompt is
# written in this file.
trim_transcript() {
	python3 - "$1" <<'TRIM'
import json, sys

# The Messages API shaped layer, which two agents name differently: Claude
# Code writes `type: assistant`, Cursor writes `role: assistant`, and the
# content blocks inside are the same shape. Keying only on `type` emptied
# every Cursor entry the first time this ran against one.
KEEP = {"user", "assistant"}
KEEP_FIELDS = ("type", "role")
DISCRIMINATORS = {"type", "subtype", "version", "role", "status"}

def strip(value, key=None):
    if key in DISCRIMINATORS and isinstance(value, (str, int, float)):
        return value
    if isinstance(value, str):
        return "<string>"
    if isinstance(value, bool) or value is None:
        return value
    if isinstance(value, (int, float)):
        return 0
    if isinstance(value, list):
        # A list stands for its first element: a field path is what anything
        # reading this file addresses, never an index.
        return [strip(value[0])] if value else []
    if isinstance(value, dict):
        return {k: strip(v, k) for k, v in value.items()}
    return value

path = sys.argv[1]
out, unparsed = [], 0
with open(path, encoding="utf-8") as f:
    for line in f:
        line = line.rstrip("\n")
        if not line:
            continue
        try:
            entry = json.loads(line)
        except ValueError:
            # Kept as it came. Nothing here understands it well enough to
            # take anything out of it, and dropping it would hide that the
            # agent wrote something this script cannot read.
            unparsed += 1
            out.append(line)
            continue
        if isinstance(entry, dict) and any(
                entry.get(f) in KEEP for f in KEEP_FIELDS):
            out.append(line)
            continue
        out.append(json.dumps(strip(entry), separators=(",", ":"),
                              ensure_ascii=False))

with open(path, "w", encoding="utf-8") as f:
    f.write("\n".join(out) + "\n")
if unparsed:
    print(f"==> {unparsed} transcript line(s) could not be parsed and were kept whole")
TRIM
}

# The session transcript, which is a second surface and a more fragile one.
# Phase 10's extractor reads it at the next session start (ADR-0026), and no
# agent documents its format, so the corpus is the only statement of what it
# actually looked like at a given version.
#
# The path comes out of the payloads rather than from a guess about where an
# agent keeps its sessions. An agent that sends no transcript_path — Copilot
# CLI sends none — simply leaves no file here, and that absence is itself
# true of the agent.
transcript="$(sed -n 's/.*"transcript_path"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' \
	"${captured[@]}" | sed 's|\\\\|\\|g' | head -1)"
if [ -n "$transcript" ]; then
	# Documented as written asynchronously, so it can still be lagging the
	# SessionEnd hook that fired a moment ago. Waiting a few seconds is the
	# difference between a corpus with a transcript and one without.
	for _ in 1 2 3 4 5; do
		[ -s "$transcript" ] && break
		sleep 1
	done
fi
if [ -n "$transcript" ] && [ -s "$transcript" ]; then
	scrub "$transcript" > "$out/transcript.jsonl"
	trim_transcript "$out/transcript.jsonl"
	echo "==> wrote the transcript ($(du -k "$out/transcript.jsonl" | cut -f1) KB)"
elif [ -n "$transcript" ]; then
	echo "==> no transcript at $transcript (it never appeared)"
else
	echo "==> $agent sent no transcript_path, so there is no transcript to keep"
fi

# Every file, not only the payloads: the transcript carries whole prompts and
# whole file contents, which is the likeliest place for a name to survive.
if grep -rl "$account" "$out" 2>/dev/null; then
	echo "the account name survived scrubbing" >&2
	exit 1
fi
echo "==> scrubbed"
