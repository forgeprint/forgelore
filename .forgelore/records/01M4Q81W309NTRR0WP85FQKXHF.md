---
schema: 1
id: 01M4Q81W309NTRR0WP85FQKXHF
type: decision
scope: team
title: "npm install right after a publish says notarget until the local cache is bypassed"
created: 2026-10-12T05:06:04Z
source: user
tainted: false
---
A package published minutes ago installs with --prefer-online and fails without it: npm serves package metadata from its own cache, so 'No matching version found' describes the cache and not the registry. The registry's public metadata lags a successful publish by a few minutes too, and a republish answering E403 'cannot publish over the previously published versions' is the proof that the version is really there. This output carries no diagnostic shape the extractor recognises, which is why it is a decision and not a fix: it is found by search, it does not arrive on its own.
