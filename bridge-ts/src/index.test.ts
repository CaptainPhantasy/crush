import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { MCPServer, textResult, errorResult, type ToolDef, type ToolResult } from './index.js'

class TestServer extends MCPServer {
  name = 'test-server'
  tools: ToolDef[] = [
    { name: 'ping', description: 'Returns pong' },
    { name: 'echo', description: 'Echoes input', inputSchema: { type: 'object', properties: { msg: { type: 'string' } } } },
  ]

  async handleToolCall(name: string, args: Record<string, unknown>): Promise<ToolResult> {
    switch (name) {
      case 'ping':
        return textResult('pong')
      case 'echo':
        return textResult(String(args.msg ?? ''))
      default:
        return errorResult(`Unknown tool: ${name}`)
    }
  }
}

describe('textResult', () => {
  it('creates a text content block', () => {
    const r = textResult('hello')
    assert.deepEqual(r.content, [{ type: 'text', text: 'hello' }])
    assert.equal(r.isError, undefined)
  })
})

describe('errorResult', () => {
  it('creates an error content block', () => {
    const r = errorResult('bad')
    assert.deepEqual(r.content, [{ type: 'text', text: 'bad' }])
    assert.equal(r.isError, true)
  })
})

describe('TestServer', () => {
  it('has correct name', () => {
    const s = new TestServer()
    assert.equal(s.name, 'test-server')
  })

  it('has correct tools', () => {
    const s = new TestServer()
    assert.equal(s.tools.length, 2)
    assert.equal(s.tools[0].name, 'ping')
    assert.equal(s.tools[1].name, 'echo')
  })

  it('handles ping', async () => {
    const s = new TestServer()
    const r = await s.handleToolCall('ping', {})
    assert.deepEqual(r.content, [{ type: 'text', text: 'pong' }])
  })

  it('handles echo', async () => {
    const s = new TestServer()
    const r = await s.handleToolCall('echo', { msg: 'hello world' })
    assert.deepEqual(r.content, [{ type: 'text', text: 'hello world' }])
  })

  it('handles unknown tool', async () => {
    const s = new TestServer()
    const r = await s.handleToolCall('bogus', {})
    assert.equal(r.isError, true)
    assert.ok(r.content[0].text?.includes('Unknown tool'))
  })
})
