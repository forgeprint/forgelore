# Forgelore as a Claude Code plugin

Forgelore is local-first, team-shared memory for coding agents. It remembers
fixes and dead ends, and injects one only when the same error comes back.
This directory is the Claude Code plugin that wires its hooks up.

## Installing

The plugin carries no binary: a plugin with a `bin/` directory is not
installable from claude.ai. Install the `forgelore` program first, by any one
of these, so that it is on your `PATH`:

```sh
npm install -g forgelore
brew install forgeprint/tap/forgelore
curl -fsSL https://raw.githubusercontent.com/forgeprint/forgelore/main/scripts/install.sh | bash
```

Then the plugin:

```
/plugin install forgelore --marketplace forgeprint/forgeprint
```

Without the program the hooks find nothing to run and the session carries on
as if the plugin were not there.

## What it does with your data

Forgelore itself makes no network calls and holds no API key. Records live
in `.forgelore/` in your repository, with its index and measurement ledger
beside them. A record you mark `team` is shared only if you commit it, and it
is masked for credentials and scanned again before it can be committed.
Nothing is recorded without you accepting it with `forgelore review`.

One feature can send text off the machine, and it is off by default:
distillation, which asks your own agent's CLI (`claude -p` for Claude Code)
to write a one-line title for a session's work. When you turn it on, that
session material goes to the CLI you are already signed in to, and from there
to its model provider, as any prompt you type would. `forgelore doctor` says
whether it is on (`distill.enabled`).

## Hooks

The hooks it registers, and why each one:

| Event | What Forgelore does | Timeout |
|---|---|---|
| `SessionStart` | Hands over a budgeted list of command and decision titles | 5 s |
| `PostToolUseFailure` (Bash) | Fingerprints the error and injects a hint if one is known | 5 s |
| `PostToolUse` (Bash) | Notices a command that failed earlier and now works, and proposes a fix | 5 s |
| `PostCompact` | Adds the agent's compaction summary to the session's work proposal; says nothing back | 5 s |
| `SessionEnd` | Says how many proposals are waiting | 1 s |

The timeouts are the outer guard. Forgelore holds itself to `hook.deadline_ms`
(500 ms by default) and gives up quietly rather than making anybody wait.
`SessionEnd` gets 1 second because Claude Code gives every `SessionEnd` hook
together a 1.5 second budget.

Every hook exits successfully, whatever happened (K7). If Forgelore is broken,
missing, or looking at a damaged store, the session carries on without it.
`forgelore doctor` is where the damage shows.
