# ADR-0033: A paired benchmark is the second instrument

- Status: Accepted
- Date: 2026-12-22
- Phase: 20

## Context

ADR-0012 commits this project to showing whether it saves anything, and
ADR-0019 says how the two arms are compared in ordinary use. The README says
Forgelore measures it. No figure has been published.

The ledger alone will not produce one soon. Thirty days of ordinary work in
this repository produced six lookups. The sessions in a ledger also differ in
what they were doing, so the two arms are compared across unlike work, and it
takes many sessions before a difference shows through that.

A figure nobody has checked against a known answer is also worth little.
`forgelore report` showed a median of 145 repeated errors per session here
where the true figure was 0, through v0.3.2, and nothing in ordinary use would
have caught it.

One thing has changed since ADR-0019. Claude Code's headless mode
(`claude -p` with a JSON output format) returns a result object to the process
that started the session. In 2.1.337 that object carries a cost, a turn count,
a duration and token counts by kind. The documentation
(code.claude.com/docs/en/headless and code.claude.com/docs/en/costs, read
2026-12-20 through a fetch that came back cut short) describes the cost as a
client-side estimate and not a bill. No list of the result's fields was found
in what was read, so the rest is observed, not documented; that the list is
absent is itself unverified.

That is not the condition ADR-0019 named for revisiting itself. It asked for
cumulative tokens somewhere a one-shot process can read them, meaning a hook
or a status-line command in somebody's ordinary session. The headless result
reaches only whoever started the session. In ordinary use nothing has changed.

## Decision

A second instrument stands beside the ledger: a **paired benchmark**,
`scripts/bench-recall.sh`. It runs one task in a throwaway repository with the
hint and without it, in pairs, and reads what each run cost from the headless
result.

`docs/measurement-method.md` is the rule for what counts as a published
result:

- The task set, the model and the number of pairs are written into that
  document and committed before a counting batch. The batch runs from a clean
  commit.
- Trial and sizing runs are disclosed and never pooled with a counting batch.
- A failed run stays in the results. How many runs each arm solved is always
  printed beside what they cost.
- A batch that shows no difference is published as that.
- A published batch ships its rows, its environment and its transcripts.

The headline is the paired difference in **cost per run in dollars**, the
agent's own estimate, as in ADR-0019. Tokens are reported beside it, by kind,
in the benchmark only.

ADR-0019 stands unchanged for ordinary use.

Until a batch is published the README says only that Forgelore measures, and
the method document says that no result exists. From the first published
batch on, the README says no more about saving than that batch shows.

Rejected:

- **Waiting for the ledger.** At six lookups a month it answers slowly, and
  on sessions nobody controlled.
- **A `forgelore bench` command.** The benchmark starts an agent, spends
  somebody's quota and depends on one agent's command-line flags. Like the
  capture and probe scripts it is how the project checks itself, not something
  a user's binary should carry, and it stays out of `ci.sh` for the same
  reason they do.
- **Tokens as the headline.** A run's tokens come in four kinds that are
  priced differently, and in the trial runs cache reads outnumbered the rest
  many times over. One total needs weights, and the weights are the price
  list. The fields are also undocumented.
- **A task that cannot be solved without the hint.** It would show that a
  hint carries information, which nobody doubts.
- **A public benchmark suite.** Its repositories come with no Forgelore
  records, and a repository with no records is the one situation where there
  is nothing to recall. The records would have to be written by us, knowing
  the answers, so it adds a dependency and removes no weakness.

## Consequences

- The result is about tasks the author chose and records written knowing the
  answer. More pairs do not fix that. A task set from somebody else would, and
  there is none.
- It is about one agent, the only one Forgelore reads a cost from today.
- A benchmark run is a hint, not a working session. What it shows is that a
  recalled fix is cheaper than rediscovering it on that task, not what a week
  of use saves. The ledger remains the only instrument for that.
- A batch spends real quota. Every counting batch needs the maintainer's yes
  with the number of runs stated first.
- The script reads fields that are observed in one version and promised by
  nobody. Nothing watches them for drift.
- Nothing in the binary changes. The ledger, the report and K12 are as they
  were.
- Phases 17 and 18 are not affected. They ask whether shortening output pays;
  this asks whether recall does.
