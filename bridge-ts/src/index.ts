/**
 * @floyd/mcp-bridge — TypeScript SDK for building MCP servers
 * compatible with the Floyd Go bridge.
 *
 * Usage:
 *   class MyServer extends MCPServer {
 *     name = 'my-server'
 *     tools = [{ name: 'ping', description: 'pong' }]
 *     async handleToolCall(name, args) { ... }
 *   }
 *   new MyServer().start()
 */

import * as readline from 'node:readline'

// --- Types ---

export interface ToolDef {
  name: string
  description?: string
  inputSchema?: Record<string, unknown>
}

export interface ContentBlock {
  type: string
  text?: string
}

export interface ToolResult {
  content: ContentBlock[]
  isError?: boolean
}

// --- JSON-RPC ---

interface JSONRPCRequest {
  jsonrpc: '2.0'
  id?: number
  method: string
  params?: unknown
}

interface JSONRPCResponse {
  jsonrpc: '2.0'
  id: number
  result?: unknown
  error?: { code: number; message: string }
}

// --- MCPServer ---

export abstract class MCPServer {
  abstract name: string
  abstract tools: ToolDef[]
  abstract handleToolCall(name: string, args: Record<string, unknown>): Promise<ToolResult>

  private nextId = 0

  /** Start listening on stdin/stdout for JSON-RPC messages. */
  start(): void {
    const rl = readline.createInterface({ input: process.stdin, terminal: false })

    rl.on('line', (line) => {
      if (!line.trim()) return
      let req: JSONRPCRequest
      try {
        req = JSON.parse(line)
      } catch {
        this.writeError(0, -32700, 'Parse error')
        return
      }
      this.handleRequest(req).catch((err) => {
        this.writeError(req.id ?? 0, -32603, String(err))
      })
    })

    rl.on('close', () => {
      process.exit(0)
    })
  }

  private async handleRequest(req: JSONRPCRequest): Promise<void> {
    switch (req.method) {
      case 'initialize':
        this.writeResult(req.id!, {
          protocolVersion: '2024-11-05',
          capabilities: {},
          serverInfo: { name: this.name, version: '1.0' },
        })
        break

      case 'initialized':
        // No response needed for notifications
        break

      case 'tools/list':
        this.writeResult(req.id!, { tools: this.tools })
        break

      case 'tools/call': {
        const params = (req.params ?? {}) as { name?: string; arguments?: Record<string, unknown> }
        if (!params.name) {
          this.writeError(req.id!, -32602, 'Missing tool name')
          return
        }
        const result = await this.handleToolCall(params.name, params.arguments ?? {})
        this.writeResult(req.id!, result)
        break
      }

      case 'shutdown':
        this.writeResult(req.id!, null)
        process.exit(0)
        break

      default:
        this.writeError(req.id!, -32601, `Method not found: ${req.method}`)
    }
  }

  private writeResult(id: number, result: unknown): void {
    const resp: JSONRPCResponse = { jsonrpc: '2.0', id, result }
    process.stdout.write(JSON.stringify(resp) + '\n')
  }

  private writeError(id: number, code: number, message: string): void {
    const resp: JSONRPCResponse = { jsonrpc: '2.0', id, error: { code, message } }
    process.stdout.write(JSON.stringify(resp) + '\n')
  }
}

// --- Helper for creating text results ---

export function textResult(text: string): ToolResult {
  return { content: [{ type: 'text', text }] }
}

export function errorResult(text: string): ToolResult {
  return { content: [{ type: 'text', text }], isError: true }
}
