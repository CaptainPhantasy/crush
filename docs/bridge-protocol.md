# Bridge Protocol Specification

**Version:** 1.0-draft
**Date:** 2026-04-25
**Status:** Design

## 1. Overview

The Floyd Bridge connects the Go execution engine (Core) to the TypeScript MCP
ecosystem (Extensible). It standardizes the existing MCP-over-stdio transport
into a reusable bridge package, adds lifecycle management, and provides a
TypeScript SDK for building MCP servers.

## 2. Transport

Two transports, matching the existing MCP server inventory:

| Transport | Use Case | Servers |
|-----------|----------|---------|
| stdio | Local Node.js processes (12 servers) | Spawns child process, communicates via stdin/stdout |
| sse | Remote HTTP endpoints (4 servers) | Connects via HTTP GET/POST, Server-Sent Events |

## 3. Protocol

JSON-RPC 2.0 over both transports. This is the standard MCP protocol — no
invention required.

### 3.1 Message Format

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "tool_name",
    "arguments": { }
  }
}
```

Response:
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": { "content": [ { "type": "text", "text": "..." } ] }
}
```

Error:
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "error": { "code": -32600, "message": "Invalid request" }
}
```

### 3.2 Methods

| Method | Direction | Purpose |
|--------|-----------|---------|
| `initialize` | Core→Server | Handshake, capability exchange |
| `initialized` | Server→Core | Confirmation |
| `tools/list` | Core→Server | Discover available tools |
| `tools/call` | Core→Server | Invoke a tool |
| `shutdown` | Core→Server | Graceful shutdown |
| `notifications/tools/list_changed` | Server→Core | Tool registry changed |

### 3.3 Lifecycle

```
Core spawns process (stdio) or connects (sse)
  → initialize (capabilities)
  → initialized
  → tools/list (discovery)
  → [normal operation: tools/call]
  → shutdown
  → Core terminates process (stdio) or disconnects (sse)
```

## 4. Configuration

MCP servers are configured in `~/.config/crush/crush.json` under the `mcp` key:

```json
{
  "mcp": {
    "server-name": {
      "command": "node",
      "args": ["/path/to/server/dist/index.js"],
      "env": { "KEY": "value" }
    }
  }
}
```

For SSE servers:
```json
{
  "mcp": {
    "remote-server": {
      "url": "https://api.example.com/mcp"
    }
  }
}
```

## 5. Bridge API (Go)

Package `internal/bridge/` provides:

```go
// Manager manages all MCP server connections.
type Manager struct { ... }

// NewManager creates a bridge manager from config.
func NewManager(cfg Config) *Manager

// Connect establishes connection to a named server.
func (m *Manager) Connect(ctx context.Context, name string) (*Connection, error)

// ListTools returns all tools from a connected server.
func (m *Manager) ListTools(ctx context.Context, name string) ([]Tool, error)

// CallTool invokes a tool on a connected server.
func (m *Manager) CallTool(ctx context.Context, name, tool string, args map[string]any) (*ToolResult, error)

// Shutdown gracefully shuts down all connections.
func (m *Manager) Shutdown(ctx context.Context) error

// Connection represents a single MCP server connection.
type Connection struct {
    Name      string
    Transport string // "stdio" or "sse"
    Tools     []Tool
}
```

## 6. TypeScript SDK

The TS side provides a base class for MCP servers:

```typescript
import { MCPServer } from '@floyd/mcp-bridge'

class MyServer extends MCPServer {
  name = 'my-server'

  tools = [
    { name: 'my_tool', description: 'Does something', inputSchema: {...} }
  ]

  async handleToolCall(name: string, args: Record<string, unknown>) {
    // implementation
    return { content: [{ type: 'text', text: 'result' }] }
  }
}

new MyServer().start() // communicates via stdio
```

## 7. Error Handling

| Scenario | Behavior |
|----------|----------|
| Server crashes | Auto-restart up to 3 times, then mark unhealthy |
| Timeout (30s) | Return error to caller, log warning |
| Invalid response | Return error, increment failure counter |
| Config missing | Skip server, log warning at startup |

## 8. Server Inventory

Current 16 servers — all configured in crush.json under `mcp`:

**stdio (12):** context-singularity, floyd-devtools, floyd-persistent-lab,
floyd-safe-ops, floyd-supercache, floyd-terminal, hivemind, lab-lead,
novel-concepts, omega, open-anvil, pattern-crystallizer

**sse (4):** web-reader, web-search-prime, zai-mcp-server (npx), zread

## 9. Migration Status

All 16 MCP servers are already configured in crush.json and functional through
the existing Go binary. The bridge package wraps the existing transport logic
into a reusable API. No configuration migration is needed — only code
reorganization.
