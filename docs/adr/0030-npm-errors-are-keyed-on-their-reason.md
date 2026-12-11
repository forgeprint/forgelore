# ADR-0030: npm errors are keyed on their reason, with the code as a fallback

- Status: Accepted
- Date: 2026-12-11
- Phase: 16
- Amends: ADR-0025

## Context

ADR-0025 keyed an npm failure on its code line alone: `npm error code E403`
became the message `code E403`. The prose lines were dropped because they
carry a log path with a timestamp.

npm spends few codes. Publishing 0.2.0 failed with E403 "You cannot publish
over the previously published versions", and Forgelore injected the record
about E403 "Package name triggered spam detection". The hint was right about
its own subject and unrelated to this one (record `01M4Q81J…`). Every 403 was
one error.

Records store only the fingerprint, not the output it came from, so a record
cannot be re-keyed after the fact.

## Decision

The reason npm gives joins the message: `code E403: You cannot publish over
the previously published versions: <version>`. It is read from the next few
lines with the same `npm error ` (or `npm ERR! `) prefix:

- a request line, `403 403 Forbidden - PUT <url> - <reason>`, gives the text
  after its last ` - `;
- any other line gives its text, after leading status numbers and npm's own
  lowercase tag (`notarget`) are dropped;
- the log-path line and blank lines are skipped.

URLs, `name@version` specs and version numbers are replaced with `<url>`,
`<package>` and `<version>`, and a trailing period is dropped. None of them
says which failure it was, and each changes from run to run.

The code-only fingerprint stays, as `Event.Fallback`. Every lookup (hook,
`recall`, MCP `recall`) asks for the specific fingerprint first and for the
fallback only when the specific one matches nothing. `recall --json` shows
the fallback.

## Consequences

- Two different 403s are two fingerprints. A record written from npm output
  now is keyed on the specific one.
- Records written before this keep matching, through the fallback, for every
  failure with their code, which is exactly as unspecific as before. Once a
  specific record exists for a failure, it is the only one injected for it.
  Nothing re-keys old records; there is no output to re-key them from.
- `record --fingerprint <code-only key>` still writes a record meant for every
  failure with that code.
- The ledger and the session state use the specific fingerprint, so `report`
  counts two different 403s as two errors.
- Only a tool that prints `<tool> error code X` gets a fallback. Every other
  error has none, and its lookup is unchanged.
- The reason is prose, so npm rewording a message changes the fingerprint.
  The fallback is what keeps that from losing the record entirely.
