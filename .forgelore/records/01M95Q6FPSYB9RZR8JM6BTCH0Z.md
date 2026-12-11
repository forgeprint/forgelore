---
schema: 1
id: 01M95Q6FPSYB9RZR8JM6BTCH0Z
type: decision
scope: team
title: "An MCP server/discover result must carry ttlMs and cacheScope, or Codex drops the server silently"
created: 2026-12-06T13:02:53Z
source: user
tainted: false
---
MCP 2026-07-28 makes DiscoverResult a CacheableResult: ttlMs and cacheScope are required (schema.ts for 2026-07-28, in the MCP specification repository). Codex CLI 0.174.0 sent server/discover twice, got a result without them, and never sent tools/list; the model reported no forgelore tools. Claude Code accepted the same result. Fixed in internal/mcp/server.go; scripts/probe-mcp.sh <agent> shows the wire on failure.
