package bridge

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestIntegrationStdioBridge tests the full Go→stdio→TS bridge pipeline.
// It spawns the compiled TS test server as a child process and communicates
// via JSON-RPC over stdin/stdout.
func TestIntegrationStdioBridge(t *testing.T) {
	// Create a temp server script that uses the bridge SDK.

	// We need a simple echo server, not the test file.
	// Create a temp server script that uses the bridge SDK.
	serverScript := createTempServer(t)
	defer os.Remove(serverScript)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "node", serverScript)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		t.Skipf("cannot start node: %v (node may not be available)", err)
	}
	defer cmd.Process.Kill()

	stdout := bufio.NewReader(stdoutPipe)

	// Test 1: Initialize
	t.Run("initialize", func(t *testing.T) {
		resp := sendRPC(t, ctx, stdin, stdout, 1, "initialize", map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "test-client", "version": "1.0"},
		})
		if resp.Error != nil {
			t.Fatalf("initialize error: %v", resp.Error)
		}
		// Verify server responded with serverInfo
		result, ok := resp.Result.(map[string]any)
		if !ok {
			t.Fatal("result is not an object")
		}
		info, _ := result["serverInfo"].(map[string]any)
		if info["name"] != "integration-test-server" {
			t.Errorf("serverInfo.name = %v, want integration-test-server", info["name"])
		}
	})

	// Test 2: List tools
	t.Run("tools_list", func(t *testing.T) {
		resp := sendRPC(t, ctx, stdin, stdout, 2, "tools/list", nil)
		if resp.Error != nil {
			t.Fatalf("tools/list error: %v", resp.Error)
		}
		result, ok := resp.Result.(map[string]any)
		if !ok {
			t.Fatal("result is not an object")
		}
		tools, _ := result["tools"].([]any)
		if len(tools) != 2 {
			t.Fatalf("tools count = %d, want 2", len(tools))
		}
		tool0, _ := tools[0].(map[string]any)
		if tool0["name"] != "ping" {
			t.Errorf("tool[0].name = %v, want ping", tool0["name"])
		}
	})

	// Test 3: Call tool
	t.Run("tools_call_ping", func(t *testing.T) {
		resp := sendRPC(t, ctx, stdin, stdout, 3, "tools/call", map[string]any{
			"name":      "ping",
			"arguments": map[string]any{},
		})
		if resp.Error != nil {
			t.Fatalf("tools/call error: %v", resp.Error)
		}
		result, ok := resp.Result.(map[string]any)
		if !ok {
			t.Fatal("result is not an object")
		}
		content, _ := result["content"].([]any)
		if len(content) == 0 {
			t.Fatal("no content in result")
		}
		block, _ := content[0].(map[string]any)
		if block["text"] != "pong" {
			t.Errorf("content[0].text = %v, want pong", block["text"])
		}
	})

	// Test 4: Call echo tool
	t.Run("tools_call_echo", func(t *testing.T) {
		resp := sendRPC(t, ctx, stdin, stdout, 4, "tools/call", map[string]any{
			"name":      "echo",
			"arguments": map[string]any{"msg": "hello bridge"},
		})
		if resp.Error != nil {
			t.Fatalf("tools/call echo error: %v", resp.Error)
		}
		result, ok := resp.Result.(map[string]any)
		if !ok {
			t.Fatal("result is not an object")
		}
		content, _ := result["content"].([]any)
		block, _ := content[0].(map[string]any)
		if block["text"] != "hello bridge" {
			t.Errorf("content[0].text = %v, want 'hello bridge'", block["text"])
		}
	})

	// Test 5: Unknown method returns error
	t.Run("unknown_method", func(t *testing.T) {
		resp := sendRPC(t, ctx, stdin, stdout, 5, "nonexistent", nil)
		if resp.Error == nil {
			t.Fatal("expected error for unknown method, got nil")
		}
		if resp.Error.Code != -32601 {
			t.Errorf("error code = %d, want -32601", resp.Error.Code)
		}
	})

	// Test 6: Shutdown
	t.Run("shutdown", func(t *testing.T) {
		resp := sendRPC(t, ctx, stdin, stdout, 6, "shutdown", nil)
		if resp.Error != nil {
			t.Fatalf("shutdown error: %v", resp.Error)
		}
	})
}

// TestIntegrationLoadRealConfig tests loading the actual crush.json config.
func TestIntegrationLoadRealConfig(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("cannot determine home dir")
	}

	configPath := filepath.Join(home, ".config", "crush", "crush.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Skipf("crush.json not found: %v", err)
	}

	var raw struct {
		MCP map[string]json.RawMessage `json:"mcp"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("parse crush.json: %v", err)
	}

	if len(raw.MCP) == 0 {
		t.Fatal("no MCP servers in crush.json")
	}

	cfg, err := LoadConfigFromMap(raw.MCP)
	if err != nil {
		t.Fatalf("LoadConfigFromMap: %v", err)
	}

	if len(cfg) != len(raw.MCP) {
		t.Errorf("loaded %d configs, want %d", len(cfg), len(raw.MCP))
	}

	// Verify all configured servers have valid transports
	for name, sc := range cfg {
		transport := sc.Transport()
		if transport != "stdio" && transport != "sse" {
			t.Errorf("server %q has unknown transport: %q", name, transport)
		}
	}

	t.Logf("Successfully loaded %d MCP server configs from crush.json", len(cfg))
}

// --- Helpers ---

type rpcResponse struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func sendRPC(t *testing.T, ctx context.Context, stdin io.Writer, stdout *bufio.Reader, id int, method string, params any) rpcResponse {
	t.Helper()

	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
	}
	if params != nil {
		req["params"] = params
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	if _, err := fmt.Fprintf(stdin, "%s\n", data); err != nil {
		t.Fatalf("write request: %v", err)
	}

	lineCh := make(chan []byte, 1)
	errCh := make(chan error, 1)
	go func() {
		line, err := stdout.ReadBytes('\n')
		if err != nil {
			errCh <- err
			return
		}
		lineCh <- line
	}()

	select {
	case <-ctx.Done():
		t.Fatalf("timeout waiting for response to %s", method)
		return rpcResponse{}
	case err := <-errCh:
		t.Fatalf("read response: %v", err)
		return rpcResponse{}
	case line := <-lineCh:
		var resp rpcResponse
		if err := json.Unmarshal(line, &resp); err != nil {
			t.Fatalf("unmarshal response: %v\nraw: %s", err, string(line))
		}
		return resp
	}
}

func createTempServer(t *testing.T) string {
	t.Helper()

	// Resolve the bridge-ts dist path
	bridgeDist, err := filepath.Abs(filepath.Join("..", "..", "bridge-ts", "dist"))
	if err != nil {
		t.Fatalf("resolve bridge path: %v", err)
	}

	script := fmt.Sprintf(`import { MCPServer, textResult } from '%s/index.js';
class IntegrationTestServer extends MCPServer {
  name = 'integration-test-server'
  tools = [
    { name: 'ping', description: 'Returns pong' },
    { name: 'echo', description: 'Echoes input', inputSchema: { type: 'object', properties: { msg: { type: 'string' } } } },
  ]
  async handleToolCall(name, args) {
    switch (name) {
      case 'ping': return textResult('pong');
      case 'echo': return textResult(String(args.msg ?? ''));
      default: return { content: [{ type: 'text', text: 'unknown' }], isError: true };
    }
  }
}
new IntegrationTestServer().start();
`, strings.ReplaceAll(bridgeDist, "'", "'\\''"))

	tmpFile, err := os.CreateTemp("", "bridge-integration-test-*.mjs")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	if _, err := tmpFile.WriteString(script); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		t.Fatalf("write temp file: %v", err)
	}
	tmpFile.Close()
	return tmpFile.Name()
}
