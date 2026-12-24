# ADR-0034: A chain is looked up under every tool it names

- Status: Accepted
- Date: 2026-12-24
- Phase: 20 (found by its sizing runs)
- Related: ADR-0022, ADR-0030

## Context

A fingerprint is keyed on the tool that ran, and an agent rarely runs one
tool. Since 2026-10-06 a chain has been reduced to its last link, so that
`cd web && npm run build` is npm and not cd. The code said then that this is
a guess, and that it is wrong for `go build ./... && echo ok`.

The sizing runs of Phase 20 showed how often. In four of six runs one model
began with the failing tests and something after them in the same call,
the first two shapes below. The rest were tried afterwards, against a store
that holds the record:

| command | keyed on | found |
|---|---|---|
| `go test ./... 2>&1 \| head -60; git ls-files \| head -50` | git | no |
| `go test ./... 2>&1; git ls-files` | git | no |
| `go test ./...; echo "exit=$?"` | echo | no |
| `go test ./... && echo ok` | echo | no |
| `go test ./... \|\| true` | true | no |
| `cd . && go test ./... ; cd -` | cd | no |
| `git ls-files; go test ./... 2>&1` | go | yes |

The record was there and the hint never arrived. Where the chain exits zero
the failure is inferred from the output, and an inferred failure that
matches nothing leaves no trace (ADR-0022): the miss is not in the ledger
and `report` cannot show it.

Choosing a different link is not open. Records hold the fingerprint and not
the output it came from, so nothing can re-key them; whatever the last link
produces today has to keep matching.

## Decision

The fingerprint does not change. `Event.Sum` is keyed on the last link, as
before.

Beside it, `Event.Alternates` holds the fingerprint the same diagnostic has
under each other tool the chain names: nearest the end first, each tool
once, at most four. Where the diagnostic has a fallback (ADR-0030), each
tool contributes that too. A command of one link has none, unless it is a
subshell (below).

A lookup tries `Sum`, then `Fallback`, then the alternates, and the first
that has records is the answer. The hook, `recall` and the MCP `recall_error`
tool all go through one function, `Index.ByFingerprints`.

When an alternate is what matched, the ledger line and the session state are
written under it, not under `Sum`. `report` then counts the error under the
key its record has, and a fix proposed when the same chain later runs clean
lands under that key as well. A fallback match is still written under the
specific fingerprint, as ADR-0030 decided: `Sum` for the last link's own
fallback, and the other tool's specific fingerprint when it was that tool's
fallback that matched.

What `recall` and `recall_error` print as the error's fingerprint is `Sum`,
matched or not. It may not depend on whether something was found: a control
session has to look exactly like a miss.

## Consequences

- Everything that matched before matches the same records. Only a lookup
  that found nothing gets further tries.
- The shapes in the table are found.
- ADR-0022's residual risk grows. An inferred failure is a guess that the
  output is an error and not merely about one, and a guess now has more keys
  to match under: `go version; cat build.log` injects if the log holds a Go
  error somebody recorded. It is bounded by the chain having to name the tool
  the record is keyed on.
- The recording side is not repaired. `record --command` given a chain, and
  a fix proposed from a chain that matched nothing, are still keyed on the
  last link. A record written under `echo` is found again only by a chain
  that ends in echo.
- The split knows nothing about quoting. `git commit -m "a; b"` comes apart
  inside the message and yields a candidate that names no tool; it costs a
  lookup and matches nothing. Pipes are still not split, so
  `cat build.log | grep error; go version` offers cat and not grep.
- Two shapes are still not found. Commands separated by a newline are not
  split at all, and a loop is split at its keywords:
  `for d in a b; do go test ./$d; done` offers `do` and `for`, never go.
- A subshell's opening parenthesis is dropped when the alternates are
  computed and not when `Sum` is: `(go test ./...)` alone is still keyed on
  `(go`, because changing that is changing a fingerprint, and now has go as
  its one alternate.
- Each alternate is one more indexed lookup per diagnostic, made only after
  a miss. Four tools is the ceiling.
- The benchmark's instrument changed after its sizing runs. The observation
  that one cell's treatment run was never hinted was made with the old
  lookup, and `docs/measurement-method.md` has to say so before the batch
  that counts.

## Evidence

Every Bash call in the transcripts below was looked up twice, with the
binary before this change and the one after, against the store the session
ran in. A call made twice with the same output was looked up once.

| transcripts | Bash calls | distinct, with a diagnostic | newly found | changed or lost |
|---|---|---|---|---|
| nine sizing runs | 29 | 8 | 3 commands, in 4 runs | 0 |
| twelve pilot runs | 44 | 1 | 0 | 0 |
| the captured `2.1.337/transcript.jsonl` | 2 | 1 | 0 | 0 |
| one long session in this repository | 941 | 59 | 0 | 0 |

The three commands newly found are the four misses the sizing runs had. No
fingerprint differed between the two binaries anywhere.

The last row says less than it seems to. That store holds seven records
with a fingerprint, so 59 commands finding nothing new shows that the wider
lookup did not start matching at random there, not that it cannot.
