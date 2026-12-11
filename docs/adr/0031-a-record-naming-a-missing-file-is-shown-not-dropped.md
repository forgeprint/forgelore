# ADR-0031: A record naming a missing file is shown, not dropped

- Status: Accepted
- Date: 2026-12-11
- Phase: 16

## Context

A record is true when it is written and nothing checks it afterwards. Code
moves: a fix that says "the parser in `internal/x/parse.go` needs the flag"
is wrong once that file is gone, and it is still injected.

The plan's product description says records that prove useless drop out of
the index over time. Measured on this repository on 2026-12-11, nothing does:

- No code removes or demotes a record for any reason. A superseded record is
  left out of injection, and that is set by a person.
- The ledger keeps one `record_id` per line, the last hit of a lookup, so it
  undercounts a lookup that matched several records. The session-start index
  writes no per-record line at all.
- 4 of the 17 records here were ever injected through the error path,
  according to that ledger (6 injections in all, 22 misses).

There is no signal that a record was useful, only that it was handed over.
Dropping records on that would drop what has simply not come up yet.

## Decision

`doctor` lists records whose title or body names a project file that does
not exist, with the missing names. `doctor --json` carries them as
`missing_files`. Superseded records are skipped.

A name counts when it has a directory in it and either sits in backticks or
ends in a known file extension: `cmd/forgelore/hook.go:263`, `` `internal/candidate` ``.
Left out: names without a directory (`release.sh` means
`scripts/release.sh` as often as a root file, and finding which would mean
walking the tree), absolute and home paths, URLs, globs and placeholders.

Nothing else changes. The record is still injected; a person decides
whether to edit it, supersede it or leave it.

## Consequences

- A record that names a file on purpose because it is gone ("x.go was
  removed, use y.go") is listed every time. That is the price of not
  dropping anything automatically, and why this is a list for a person.
- A path in another repository is flagged too. One record here did that and
  was reworded to say where the file lives without spelling it as a path.
- Symbols are not checked. A function name in backticks looks like any other
  identifier, a config key or a flag, and checking it would mean searching
  every file in the project from `doctor`.
- The claim that useless records drop out stays unimplemented. It needs a
  usefulness signal first, and the ledger's single `record_id` per line is
  not one.
