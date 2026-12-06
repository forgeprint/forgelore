# ADR-0029: The compaction summary is work memory

- Status: Accepted
- Date: 2026-12-06
- Phase: 10.1
- Amends: ADR-0020, ADR-0028

## Context

Phase 10.1 was planned around `PreCompact`: catch what compaction is about to
throw away before it goes. The premise did not survive a measurement.
Claude Code compacts the model's context, not the transcript file — a local
transcript here holds 1,500 user and assistant entries before its compaction
boundary. The harvest at the next session start can already read all of it.

What it cannot read is a long session's beginning. The harvest reads the last
8 MB of a transcript (`worklog.Cap`), and one of the six transcripts on the
machine this was measured on is 19 MB. Those are the sessions that compact.

`PostCompact` carries `compact_summary`: the summary the agent itself wrote
of the session so far, to carry on from. That is the judgement half of work
memory (ADR-0026) — the agent's own account — written by a model call the
agent was making anyway, at the moment the session's early part leaves its
context.

## Decision

A sixth canonical event, `session_compacted`, carrying the summary. A mapping
names it with a `summary` path.

On it, the summary is redacted, cut to its last 8 KB, and folded into the
session's waiting work candidate with `candidate.Upsert`, under a heading
that says it came from a compaction. The harvest at the next session start
folds its facts into the same candidate, so a session is still one decision
in `review`. Nothing is injected, and the hook prints nothing.

ADR-0028 asked the next addition to answer why it is not a mapping detail.
It is not because it carries a field no other event has, and because what
Forgelore does with it — write a candidate — is not what any of the five
does.

The tail is kept rather than the head for the reason the harvest keeps the
tail: a summary ends with where the work stands, and that is what the next
session needs.

## Consequences

- Only Claude Code documents a summary on this event. Codex documents
  `PostCompact` with `trigger` only, and Copilot CLI has `preCompact` alone.
  Their mappings map nothing; they lose this feature and nothing else.
- The summary is model-written text in a candidate's body. That is no
  different from the closing words the harvest already takes from the
  transcript, and it reaches a record only through `review`. The title stays
  a person's (or distillation's, marked as such).
- A summary can repeat a secret from the session. It is redacted before it
  is written (ADR-0013), and the test that holds that is the same shape as
  the harvest's.
- The plugin gains a `PostCompact` hook. A Forgelore older than this change
  reading the newer plugin's event gets "unknown kind" from the mapping it
  was built with only if it is also given the newer mapping file; the
  embedded mapping is the binary's own, so in practice the event is ignored.
- `PreCompact` is not used. Its stdout becomes instructions for the summary,
  so a hook that printed anything there would be steering what the agent
  remembers — not something a memory layer should do quietly.
