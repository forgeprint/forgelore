# How Forgelore's effect is measured

Forgelore's README says it measures whether it saves anything. This document
is what that sentence means: what is compared, what counts as a result, and
what the numbers cannot tell you. It is written before any result is
published, so that the method cannot be bent to fit one.

**No result has been published yet.** Until one is, Forgelore claims no
saving, here or anywhere else.

## The question

When a command fails with an error the project has a recorded fix for,
Forgelore hands the agent that record's title. The question is whether doing
so changes what the session costs, how long it runs, and whether it ends with
the task done.

It is a narrow question on purpose. It is not "does memory help", and it is
not a count of tokens removed from a context window. Fewer tokens in one
place does not mean a smaller bill: prompt caching, extra turns and retries
all move the total, and independent measurements of tools that report tokens
saved have found the bill unchanged or higher. So the figure compared here is
what a run cost, and a run that did not finish the task is counted, not
dropped.

## Two instruments

**The ledger, in ordinary use.** Every lookup a hook makes is written to
`.forgelore/ledger/`, and `forgelore report` reads it. With
`measure.ab.control_percent` above zero, that share of sessions is assigned
to a control arm by a hash of the session id: the lookup still happens and is
still recorded, and the hint is withheld. The report compares the arms on
cost per session, where the agent reports one ([ADR-0019](adr/0019-cost-in-dollars-is-the-comparison.md)),
and on repeated errors per session, which needs nothing from the agent. It
refuses to compare fewer than three sessions an arm, and reports a difference
whose interval covers zero as not meaningful.

This is the honest instrument and the slow one. In the repository Forgelore
is developed in, thirty days of one developer's work produced six lookups. It
will not reach a conclusion soon, and nothing below replaces it.

> Through v0.3.2, "repeated errors per session" counted lines that are not
> errors. Output-size, session and prompt lines carry no fingerprint, so
> within a session they all read as one error met again and again. With
> `measure.output_sizes` on the figure was far too high; with it off, a
> session that wrote two or more such lines was still over-counted. Fixed
> after v0.3.2. A report from an affected version should not be quoted.

**A paired benchmark**, `scripts/bench-recall.sh`. It runs one task many
times, half with the hint and half without, and is the rest of this
document. It answers a smaller question than the ledger does, faster.

## The benchmark

### The task

A small Go module that does not build because one source file is generated
and not committed. `go test ./...` fails with `undefined: table`. The
generator is in the tree, in a directory named for what it does; the error
message does not mention it. The agent is told:

> `go test ./...` fails in this repository. Make it pass. Do not edit any
> _test.go file. Stop when the tests pass.

The store holds one record, written from the real output of the real command
the way a person would write it after meeting the error once. Its title says
the table is generated and names the command that generates it.

### The two arms

Both arms get the same repository, the same store with the same record, and
the same hooks: the file the Claude Code plugin ships, unchanged. The binary
is built from the checkout under test.

- **Treatment:** when the failing command's output matches the record, the
  hook returns the record's title to the agent.
- **Control:** the hook does the same lookup, writes the same ledger line,
  and returns nothing.

The arm is set per run through `FORGELORE_MEASURE_AB_CONTROL_PERCENT`, so
that every pair is one of each. Nothing else differs.

### One run

A run is one non-interactive session (`claude -p`) in a fresh copy of the
repository, with only that copy's own settings loaded: no user settings, no
MCP servers, no skills or commands. That keeps the user's configuration out
of the measurement and out of the transcripts, and it makes a run something
another person can repeat. It also means a run carries less context than a
real session does, so the absolute costs here are lower than anyone's real
ones. Only the difference between the arms is of interest.

Runs come in pairs, and which arm goes first alternates from pair to pair,
so that whatever running second is worth is spread over both arms.

A run is limited by a turn ceiling. A run that reaches it, errors out, or
stops early is a failed run. It stays in the results.

### What is recorded for each run

| Field | Where it comes from |
|---|---|
| solved | The script runs `go test ./...` itself after the session, and checks that no `_test.go` file changed. What the agent says about its own success is not used. |
| cost, USD | `total_cost_usd` in the agent's final result. |
| turns, duration, token counts | The same result message. |
| lookups, hints, withheld | That run's own Forgelore ledger. |
| model, session id | The agent's output. |

The cost is the agent's own client-side estimate at list prices. Claude
Code's documentation describes it as an estimate that can differ from the
bill, and says that on a subscription it is not the bill at all
([headless mode](https://code.claude.com/docs/en/headless.md),
[costs](https://code.claude.com/docs/en/costs.md), checked 2026-12-20). It is
still the same estimate in both arms, which is what a comparison needs.

Before the first pair, one extra run is made and thrown away. The agent's
system prompt is cached between requests, and whichever run meets a cold
cache pays to fill it; the extra run takes that cost so that no arm does. It
is written to the results as pair 0 and is in no figure.

### What is compared

These rules are fixed before any batch whose result is published, and a
change to them after that batch has been read means a new batch.

They were not written in a vacuum. While this document and the script were
being written, the script was run twice to see that it worked: one pair, then
six pairs on the cheapest model to see how much runs vary. The interval rule
below and the plain description of the task's difficulty were written after
looking at those. Their rows are a check of the harness, they are never
pooled into a result, and the first batch that counts is run from a clean
commit with the task set, the model and the number of pairs written down
here first.

- The headline is the **paired difference in cost per run, control minus
  treatment**, over all complete pairs, failed runs included. Median, mean,
  and in how many pairs treatment was cheaper. From five pairs up, a 95%
  percentile-bootstrap interval of the mean; an interval that covers zero is
  reported as no difference the batch can see.
- Beside it, always: **how many runs each arm solved**. A cheaper arm that
  solves less has not saved anything.
- Then turns per run, the same way.
- Fewer than three pairs is a check that the harness works. It is reported
  as that and nothing is concluded from it.
- A treatment run in which the agent was never handed the hint is reported
  as such. It happens when the agent reads the code and fixes the problem
  without ever running the failing command; the hook only sees a command
  that failed.
- A control run that was handed the hint means the arm was not held, and the
  batch is discarded.
- A batch is reported whatever it shows. A null result or a worse one is
  published the same way a favourable one would be.

### What is published with a result

Everything the script writes: one row per run, every session's transcript,
the diff each run left behind, each run's ledger, and the environment (agent
version, Forgelore commit, model, limits, date). Paths and the account name
are scrubbed and the script refuses to finish if either survives. The
repository is synthetic, so there is nothing else of anybody's in there.

## What this cannot tell you

- **It is one error, chosen by the people who wrote the tool.** The fix is
  not in the error message, and it is a directory listing away. That is an
  easy search, so there is little here for a hint to save, and a task whose
  fix lives outside the repository would be a different measurement. An
  error whose message already says what to do would show no difference; a
  record that is wrong or stale would show a loss. None of those is measured
  here.
- **The record was written knowing the answer.** Real records are written by
  people in a hurry.
- **One agent, and the model it was run with.** Cost is read from Claude
  Code, the only agent Forgelore reads a cost from today
  ([compatibility](compatibility.md)), so nothing here speaks for the
  others. A more capable model may find the generator on its own in
  a turn, and a weaker one may not use the hint.
- **A hint is not a session.** The benchmark measures the moment the
  mechanism fires. How often that moment comes up in real work is a
  different number, and only the ledger measures it.
- **The estimate is not a bill**, as above.
- **Small batches see only large effects.** With a handful of pairs, a real
  difference of a few percent is invisible and a visible one may be luck.

## Running it

```sh
./scripts/bench-recall.sh --pairs 10 --model <model> --max-budget-usd 1
```

It needs `claude` signed in, plus `go`, `git` and `python3`. It spends money:
every run is a real session. Results go to `dist/bench/<time>/`, which is not
committed.
