---
schema: 1
id: 01M9QPJF23W24XHGRC0QYRGYMZ
type: decision
scope: team
title: "mcp-publisher login github cannot publish to an org namespace; use a read:org token or Actions OIDC"
created: 2026-12-13T12:38:17Z
source: user
tainted: false
---
The device flow's GitHub App token cannot read org membership, so io.github.<org>/... is refused for everyone, Owner included (modelcontextprotocol/registry#1468). Use 'mcp-publisher login github --token' with a classic PAT holding only read:org, or 'login github-oidc' in Actions, whose job needs the id-token permission set to write. A token without read:org silently grants only the personal namespace. The npm package must also carry mcpName equal to server.json's name; forgelore 0.3.1 does not, so the first publishable version is 0.3.2.
