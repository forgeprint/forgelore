#!/usr/bin/env bash
# Asks whether a coding agent's MCP client really reaches `forgelore mcp`.
#
# "Never connected" in docs/compatibility.md is a statement about each
# agent's client, and the only way to change it is to watch one connect. This
# script builds Forgelore from this tree, opens a throwaway project holding
# one decision whose title carries a random token, and starts the agent with
# `forgelore mcp` added for that one session. The server runs behind a
# wrapper that keeps every byte each way, so the answer comes from what was
# said on the wire, not from what the model claims.
#
# It answers five things: did the client connect, which protocol revision it
# spoke, whether the model called `search`, whether it called `recall_error`
# and passed a `session` (unprompted: the prompt never mentions one, because
# whether a model does on its own is the question), and whether the token
# from the search result came back in the reply.
#
# Nothing is written to the user's own agent configuration or to the corpus.
# Each agent is given the server with a per-session flag, or in a project
# file inside the throwaway directory. It costs one model session.
#
# Usage: probe-mcp.sh <agent>   (claude-code, codex-cli, copilot-cli, cursor, qwen-code)
set -euo pipefail
cd "$(dirname "$0")/.."
repo="$PWD"

agent="${1:-}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
wrapper="$work/forgelore-mcp.sh"
project="$work/project"

# Each profile names the binary, how to ask its version, and how to run one
# session with the wrapper as an MCP server called "forgelore".
case "$agent" in
claude-code)
	bin=claude
	run_session() {
		printf '{"mcpServers":{"forgelore":{"command":"%s"}}}' "$wrapper" > "$work/mcp.json"
		"$bin" -p "$1" --mcp-config "$work/mcp.json" --strict-mcp-config \
			--allowedTools "mcp__forgelore__search,mcp__forgelore__recall_error,mcp__forgelore__get"
	}
	;;
codex-cli)
	bin=codex
	# -c overrides one key of ~/.codex/config.toml for this run and writes
	# nothing back. exec cannot ask for approval, so it is bypassed, as the
	# capture script does.
	run_session() {
		"$bin" exec --skip-git-repo-check --dangerously-bypass-approvals-and-sandbox \
			-c "mcp_servers.forgelore.command=\"$wrapper\"" "$1"
	}
	;;
copilot-cli)
	bin=copilot
	# --additional-mcp-config augments ~/.copilot/mcp-config.json for this
	# session only. "local" is the stdio type in GitHub's documented example.
	run_session() {
		printf '{"mcpServers":{"forgelore":{"type":"local","command":"%s","args":[],"tools":["*"]}}}' \
			"$wrapper" > "$work/mcp.json"
		"$bin" -p "$1" --additional-mcp-config "@$work/mcp.json" --allow-all-tools
	}
	;;
cursor)
	bin=cursor-agent
	# A project .cursor/mcp.json, inside the throwaway project. --approve-mcps
	# because print mode cannot ask, --trust for the workspace.
	run_session() {
		mkdir -p "$project/.cursor"
		printf '{"mcpServers":{"forgelore":{"type":"stdio","command":"%s"}}}' "$wrapper" \
			> "$project/.cursor/mcp.json"
		"$bin" -p --force --trust --approve-mcps "$1"
	}
	;;
qwen-code)
	bin=qwen
	# A project .qwen/settings.json inside the throwaway project. "trust"
	# skips the per-call confirmation; --yolo approves the project's own
	# configuration, which a headless run cannot ask about. --mcp-config
	# exists but its value format is not documented.
	run_session() {
		mkdir -p "$project/.qwen"
		printf '{"mcpServers":{"forgelore":{"command":"%s","trust":true}}}' "$wrapper" \
			> "$project/.qwen/settings.json"
		"$bin" -p "$1" --yolo
	}
	;;
*)
	echo "usage: probe-mcp.sh <agent>   (claude-code, codex-cli, copilot-cli, cursor, qwen-code)" >&2
	exit 1
	;;
esac

command -v "$bin" >/dev/null || { echo "$bin is not on PATH" >&2; exit 1; }
version="$("$bin" --version 2>/dev/null | tr -d '\r' | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)"
[ -n "$version" ] || { echo "could not read $bin's version" >&2; exit 1; }
echo "==> $agent $version"

echo "==> building forgelore from this tree"
go build -o "$work/forgelore" ./cmd/forgelore

mkdir -p "$project"
token="PROBE-$(od -An -N6 -tx1 /dev/urandom | tr -d ' \n')"
(
	cd "$project"
	git init -q
	"$work/forgelore" init >/dev/null
	"$work/forgelore" record --type decision --scope team \
		--title "The probe widget is configured by $token" \
		--body "Written by scripts/probe-mcp.sh; the token is random." >/dev/null
)

# Every byte each way is kept. The server writes protocol messages only to
# stdout, so the two files are the whole conversation.
cat > "$wrapper" <<WRAP
#!/usr/bin/env bash
tee -a "$work/in.jsonl" | "$work/forgelore" mcp --dir "$project" | tee -a "$work/out.jsonl"
WRAP
chmod +x "$wrapper"
touch "$work/in.jsonl" "$work/out.jsonl"

prompt="Use the forgelore MCP server's tools, and nothing else: no shell, no files. First, search its memory for: probe widget. Second, look up this error with its recall_error tool: ./main.go:4:2: undefined: greet. Then end your reply with the word beginning PROBE- that the search result contained, exactly as given, or with NO-PROBE if there was none."

echo "==> running a session"
( cd "$project" && run_session "$prompt" > "$work/session.log" 2>&1 ) || true
tail -3 "$work/session.log"

calls() { grep '"tools/call"' "$work/in.jsonl" | grep -cE "\"name\": *\"$1\"" || true; }
proto="$(grep -oE '"protocolVersion": *"[^"]*"' "$work/in.jsonl" | head -1 | sed 's/.*"\([^"]*\)"$/\1/' || true)"
if [ -z "$proto" ]; then
	proto="$(grep -oE '"io.modelcontextprotocol/protocolVersion": *"[^"]*"' "$work/in.jsonl" | head -1 | sed 's/.*"\([^"]*\)"$/\1/' || true)"
fi
searches="$(calls search)"
recalls="$(calls recall_error)"
with_session="$(grep '"tools/call"' "$work/in.jsonl" | grep -E '"name": *"recall_error"' | grep -cE '"session": *"[^"]' || true)"

echo
echo "agent       $agent $version"
if [ ! -s "$work/in.jsonl" ]; then
	echo "connected   no: the server was never started or never spoken to"
	exit 1
fi
echo "connected   yes, $(wc -l < "$work/in.jsonl" | tr -d ' ') message(s) in, $(wc -l < "$work/out.jsonl" | tr -d ' ') out"
echo "protocol    ${proto:-unknown}"
echo "search      $searches call(s)"
echo "recall      $recalls call(s), $with_session with a session"
if grep -q "$token" "$work/session.log"; then
	echo "reply       repeated $token"
else
	echo "reply       did not repeat the token"
	# The throwaway directory goes with the script, so the conversation is
	# shown here or not at all. A failed probe is only worth anything with it.
	echo
	echo "--- client to server"
	cut -c1-2000 "$work/in.jsonl"
	echo "--- server to client"
	cut -c1-2000 "$work/out.jsonl"
	exit 1
fi
