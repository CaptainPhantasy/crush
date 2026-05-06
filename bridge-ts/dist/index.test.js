"use strict";
var __importDefault = (this && this.__importDefault) || function (mod) {
    return (mod && mod.__esModule) ? mod : { "default": mod };
};
Object.defineProperty(exports, "__esModule", { value: true });
const node_test_1 = require("node:test");
const strict_1 = __importDefault(require("node:assert/strict"));
const index_js_1 = require("./index.js");
class TestServer extends index_js_1.MCPServer {
    name = 'test-server';
    tools = [
        { name: 'ping', description: 'Returns pong' },
        { name: 'echo', description: 'Echoes input', inputSchema: { type: 'object', properties: { msg: { type: 'string' } } } },
    ];
    async handleToolCall(name, args) {
        switch (name) {
            case 'ping':
                return (0, index_js_1.textResult)('pong');
            case 'echo':
                return (0, index_js_1.textResult)(String(args.msg ?? ''));
            default:
                return (0, index_js_1.errorResult)(`Unknown tool: ${name}`);
        }
    }
}
(0, node_test_1.describe)('textResult', () => {
    (0, node_test_1.it)('creates a text content block', () => {
        const r = (0, index_js_1.textResult)('hello');
        strict_1.default.deepEqual(r.content, [{ type: 'text', text: 'hello' }]);
        strict_1.default.equal(r.isError, undefined);
    });
});
(0, node_test_1.describe)('errorResult', () => {
    (0, node_test_1.it)('creates an error content block', () => {
        const r = (0, index_js_1.errorResult)('bad');
        strict_1.default.deepEqual(r.content, [{ type: 'text', text: 'bad' }]);
        strict_1.default.equal(r.isError, true);
    });
});
(0, node_test_1.describe)('TestServer', () => {
    (0, node_test_1.it)('has correct name', () => {
        const s = new TestServer();
        strict_1.default.equal(s.name, 'test-server');
    });
    (0, node_test_1.it)('has correct tools', () => {
        const s = new TestServer();
        strict_1.default.equal(s.tools.length, 2);
        strict_1.default.equal(s.tools[0].name, 'ping');
        strict_1.default.equal(s.tools[1].name, 'echo');
    });
    (0, node_test_1.it)('handles ping', async () => {
        const s = new TestServer();
        const r = await s.handleToolCall('ping', {});
        strict_1.default.deepEqual(r.content, [{ type: 'text', text: 'pong' }]);
    });
    (0, node_test_1.it)('handles echo', async () => {
        const s = new TestServer();
        const r = await s.handleToolCall('echo', { msg: 'hello world' });
        strict_1.default.deepEqual(r.content, [{ type: 'text', text: 'hello world' }]);
    });
    (0, node_test_1.it)('handles unknown tool', async () => {
        const s = new TestServer();
        const r = await s.handleToolCall('bogus', {});
        strict_1.default.equal(r.isError, true);
        strict_1.default.ok(r.content[0].text?.includes('Unknown tool'));
    });
});
