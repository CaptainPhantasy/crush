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
export interface ToolDef {
    name: string;
    description?: string;
    inputSchema?: Record<string, unknown>;
}
export interface ContentBlock {
    type: string;
    text?: string;
}
export interface ToolResult {
    content: ContentBlock[];
    isError?: boolean;
}
export declare abstract class MCPServer {
    abstract name: string;
    abstract tools: ToolDef[];
    abstract handleToolCall(name: string, args: Record<string, unknown>): Promise<ToolResult>;
    private nextId;
    /** Start listening on stdin/stdout for JSON-RPC messages. */
    start(): void;
    private handleRequest;
    private writeResult;
    private writeError;
}
export declare function textResult(text: string): ToolResult;
export declare function errorResult(text: string): ToolResult;
