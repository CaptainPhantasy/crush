"use strict";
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
var __createBinding = (this && this.__createBinding) || (Object.create ? (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    var desc = Object.getOwnPropertyDescriptor(m, k);
    if (!desc || ("get" in desc ? !m.__esModule : desc.writable || desc.configurable)) {
      desc = { enumerable: true, get: function() { return m[k]; } };
    }
    Object.defineProperty(o, k2, desc);
}) : (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    o[k2] = m[k];
}));
var __setModuleDefault = (this && this.__setModuleDefault) || (Object.create ? (function(o, v) {
    Object.defineProperty(o, "default", { enumerable: true, value: v });
}) : function(o, v) {
    o["default"] = v;
});
var __importStar = (this && this.__importStar) || (function () {
    var ownKeys = function(o) {
        ownKeys = Object.getOwnPropertyNames || function (o) {
            var ar = [];
            for (var k in o) if (Object.prototype.hasOwnProperty.call(o, k)) ar[ar.length] = k;
            return ar;
        };
        return ownKeys(o);
    };
    return function (mod) {
        if (mod && mod.__esModule) return mod;
        var result = {};
        if (mod != null) for (var k = ownKeys(mod), i = 0; i < k.length; i++) if (k[i] !== "default") __createBinding(result, mod, k[i]);
        __setModuleDefault(result, mod);
        return result;
    };
})();
Object.defineProperty(exports, "__esModule", { value: true });
exports.MCPServer = void 0;
exports.textResult = textResult;
exports.errorResult = errorResult;
const readline = __importStar(require("node:readline"));
// --- MCPServer ---
class MCPServer {
    nextId = 0;
    /** Start listening on stdin/stdout for JSON-RPC messages. */
    start() {
        const rl = readline.createInterface({ input: process.stdin, terminal: false });
        rl.on('line', (line) => {
            if (!line.trim())
                return;
            let req;
            try {
                req = JSON.parse(line);
            }
            catch {
                this.writeError(0, -32700, 'Parse error');
                return;
            }
            this.handleRequest(req).catch((err) => {
                this.writeError(req.id ?? 0, -32603, String(err));
            });
        });
        rl.on('close', () => {
            process.exit(0);
        });
    }
    async handleRequest(req) {
        switch (req.method) {
            case 'initialize':
                this.writeResult(req.id, {
                    protocolVersion: '2024-11-05',
                    capabilities: {},
                    serverInfo: { name: this.name, version: '1.0' },
                });
                break;
            case 'initialized':
                // No response needed for notifications
                break;
            case 'tools/list':
                this.writeResult(req.id, { tools: this.tools });
                break;
            case 'tools/call': {
                const params = (req.params ?? {});
                if (!params.name) {
                    this.writeError(req.id, -32602, 'Missing tool name');
                    return;
                }
                const result = await this.handleToolCall(params.name, params.arguments ?? {});
                this.writeResult(req.id, result);
                break;
            }
            case 'shutdown':
                this.writeResult(req.id, null);
                process.exit(0);
                break;
            default:
                this.writeError(req.id, -32601, `Method not found: ${req.method}`);
        }
    }
    writeResult(id, result) {
        const resp = { jsonrpc: '2.0', id, result };
        process.stdout.write(JSON.stringify(resp) + '\n');
    }
    writeError(id, code, message) {
        const resp = { jsonrpc: '2.0', id, error: { code, message } };
        process.stdout.write(JSON.stringify(resp) + '\n');
    }
}
exports.MCPServer = MCPServer;
// --- Helper for creating text results ---
function textResult(text) {
    return { content: [{ type: 'text', text }] };
}
function errorResult(text) {
    return { content: [{ type: 'text', text }], isError: true };
}
