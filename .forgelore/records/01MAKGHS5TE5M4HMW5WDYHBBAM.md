---
schema: 1
id: 01MAKGHS5TE5M4HMW5WDYHBBAM
type: decision
scope: team
title: "A failing command followed by another in a chain is keyed on the last link; the lookup tries the chain's other tools (ADR-0034)"
created: 2026-12-24T07:51:47Z
source: user
tainted: false
tags: [fingerprint, agents]
related: [01M47KN8KW33QGPP4R25D8MZDA]
---
A chain is keyed on its last link, so `go test ./...; echo "exit=$?"` is echo and `go test ./... 2>&1 | head -60; git ls-files` is git. Since ADR-0034 (not in v0.3.3, which misses these) the lookup also tries the fingerprint the diagnostic has under every other tool the chain names, so the record keyed on go is found; the fingerprint itself did not change. Pipes were already handled: the first element of a pipeline is the tool. What is still not handled is the recording side: `record --command` given a chain keys the record on the last link, so pass the plain command, or --fingerprint. When a lookup comes back empty, read the command the model actually wrote and run `forgelore recall --json --command '<it>'` to see which tool it was keyed on.
