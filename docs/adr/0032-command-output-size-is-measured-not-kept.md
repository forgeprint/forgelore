# ADR-0032: Command output size is measured, never kept

- Status: Accepted
- Date: 2026-12-11
- Phase: 17

## Context

Shortening a command's output before the model reads it is a bet. The one
public benchmark of the idea (context-mode, reviewed 2026-12-11 in
`ilerleme.md`) reports savings from a scripted measurement, and its own live
comparison shows sessions that got more expensive. Claude Code already files
a successful command's output away past 30,000 characters and cuts a failed
one to about 10,000 (code.claude.com/docs/en/tools-reference, read
2026-12-11), so whatever is left to win sits below those limits.

Before deciding anything, this project needs to know how much of its own
command output falls where.

What the hook can see, from code.claude.com/docs/en/hooks (read
2026-12-11):

- `PostToolUse` for Bash carries `tool_response` with `stdout`, `stderr`,
  `interrupted` and `isImage`. Whether it is the full output or already cut
  is not documented.
- `PostToolUseFailure` carries no `tool_response`, only `error`, which
  Claude Code middle-truncates around a `... [N characters truncated] ...`
  marker. At what length is not documented.
- A hook can replace what the model sees with
  `hookSpecificOutput.updatedToolOutput` on `PostToolUse`. On
  `PostToolUseFailure` this is not documented.

## Decision

A new ledger event, `output`, records for each command the tool name, the
size of the output the mapping reads (characters and bytes), how many
characters the agent had already cut (read from its marker, and added to the
character count), and whether the agent reported the command as failed. The
output text is never written.

It is off unless `measure.output_sizes` is set, and it rides on the hooks
already installed: Bash only, no new matcher, no new process.

`report` shows, separately for succeeded and failed commands, how many fell
under 4,000 characters, 4,000 to 10,000, 10,000 to 30,000 and over 30,000,
and what share of the characters each band holds.

This repository turns it on in its team config, because it is the project
whose decision this is.

## Consequences

- Nothing any session sees changes, in either A/B arm.
- Off by default: a user who did not ask this question does not get a ledger
  line for every shell command.
- What is measured is what the mapping reads: `stdout` for a success (not
  `stderr`), `error` for a failure.
- **Amended 2026-12-12, from a capture.** Claude Code 2.1.337 does cut a
  large success before the hook: a command printing 99,991 characters
  arrived as the first 30,000 in `tool_response.stdout`, with two fields
  the documentation does not name — `persistedOutputPath` and
  `persistedOutputSize` (99,991). The mapping reads the second through a
  new optional key, `output_size`, so the over-30,000 band is real. The
  failure of the same command arrived as `error`, about 10,000 characters
  with `[20012 characters truncated]`: cut to 30,000 first and then in the
  middle, so a failure over 30,000 still reads as roughly 30,000. The
  capture is `testdata/agents/claude-code/2.1.337/large-output/`.
- A failure's size is reconstructed from Claude Code's marker. If that
  marker changes wording, the failure band undercounts silently, and the
  bands for failures should be read with that in mind.
- Faz 18 can only act on successful commands unless `updatedToolOutput` is
  shown to work on `PostToolUseFailure`, so the succeeded column is the one
  that decides it.
