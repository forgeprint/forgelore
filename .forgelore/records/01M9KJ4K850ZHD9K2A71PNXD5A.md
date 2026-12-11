---
schema: 1
id: 01M9KJ4K850ZHD9K2A71PNXD5A
type: decision
scope: team
title: "An MCP tool's structuredContent must be a JSON object, or Cursor rejects every call"
created: 2026-12-11T22:03:50Z
source: user
tainted: false
---
The 2026-07-28 and 2025-11-25 schemas type CallToolResult.structuredContent as an object. search and recall_error used to put an array there. Claude Code 2.1.337, Codex 0.174.0 and Copilot 1.0.121 accepted it; Cursor 2026.12.04 rejected it on the client side ('structuredContent expected a record, got an array'), so the server answered correctly and the model saw only failures. Wrap lists in an object: {"results": [...]}, {"errors": [...]}. TestStructuredContentIsAnObject in internal/mcp holds it; scripts/probe-mcp.sh cursor is how it was found. A client that tolerates a shape is not evidence the shape is valid.
