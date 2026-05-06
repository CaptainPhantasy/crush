package bridge

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestServerConfigTransport(t *testing.T) {
	tests := []struct {
		name string
		cfg  ServerConfig
		want string
	}{
		{
			name: "stdio when command set",
			cfg:  ServerConfig{Command: "node", Args: []string{"server.js"}},
			want: "stdio",
		},
		{
			name: "sse when url set",
			cfg:  ServerConfig{URL: "https://api.example.com/mcp"},
			want: "sse",
		},
		{
			name: "stdio when both set (command wins)",
			cfg:  ServerConfig{Command: "node", URL: "https://example.com"},
			want: "stdio",
		},
		{
			name: "stdio when neither set",
			cfg:  ServerConfig{},
			want: "stdio",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.Transport(); got != tt.want {
				t.Errorf("Transport() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadConfigFromMap(t *testing.T) {
	raw := map[string]json.RawMessage{
		"test-server": json.RawMessage(`{
			"command": "node",
			"args": ["/path/to/server.js"],
			"env": {"KEY": "value"}
		}`),
		"remote-server": json.RawMessage(`{
			"url": "https://api.example.com/mcp"
		}`),
	}

	cfg, err := LoadConfigFromMap(raw)
	if err != nil {
		t.Fatalf("LoadConfigFromMap() error = %v", err)
	}

	if len(cfg) != 2 {
		t.Errorf("len(cfg) = %d, want 2", len(cfg))
	}

	ts, ok := cfg["test-server"]
	if !ok {
		t.Fatal("test-server not in config")
	}
	if ts.Command != "node" {
		t.Errorf("Command = %q, want %q", ts.Command, "node")
	}
	if len(ts.Args) != 1 || ts.Args[0] != "/path/to/server.js" {
		t.Errorf("Args = %v, want [/path/to/server.js]", ts.Args)
	}
	if ts.Transport() != "stdio" {
		t.Errorf("Transport() = %q, want stdio", ts.Transport())
	}

	rs, ok := cfg["remote-server"]
	if !ok {
		t.Fatal("remote-server not in config")
	}
	if rs.URL != "https://api.example.com/mcp" {
		t.Errorf("URL = %q, want https://api.example.com/mcp", rs.URL)
	}
	if rs.Transport() != "sse" {
		t.Errorf("Transport() = %q, want sse", rs.Transport())
	}
}

func TestLoadConfigFromMapInvalid(t *testing.T) {
	raw := map[string]json.RawMessage{
		"bad": json.RawMessage(`not json`),
	}
	_, err := LoadConfigFromMap(raw)
	if err == nil {
		t.Error("LoadConfigFromMap() should error on invalid JSON")
	}
}

func TestNewManager(t *testing.T) {
	cfg := map[string]ServerConfig{
		"s1": {Command: "node"},
		"s2": {URL: "https://example.com"},
	}

	m := NewManager(cfg)
	if m == nil {
		t.Fatal("NewManager() returned nil")
	}
	if len(m.Config()) != 2 {
		t.Errorf("Config() len = %d, want 2", len(m.Config()))
	}
	if len(m.ConnectionNames()) != 0 {
		t.Errorf("ConnectionNames() should be empty, got %v", m.ConnectionNames())
	}
}

func TestManagerConnectNotConfigured(t *testing.T) {
	m := NewManager(map[string]ServerConfig{})
	_, err := m.Connect(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Connect() should error for unconfigured server")
	}
}

func TestManagerShutdownEmpty(t *testing.T) {
	m := NewManager(map[string]ServerConfig{})
	if err := m.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown() on empty manager error = %v", err)
	}
}

func TestConnectionHealth(t *testing.T) {
	conn := &Connection{
		Name:      "test",
		Transport: "stdio",
		healthy:   true,
	}

	if !conn.IsHealthy() {
		t.Error("IsHealthy() should be true")
	}

	conn.mu.Lock()
	conn.healthy = false
	conn.mu.Unlock()

	if conn.IsHealthy() {
		t.Error("IsHealthy() should be false after set")
	}
}

func TestConnectionClose(t *testing.T) {
	conn := &Connection{Name: "test"}
	if err := conn.Close(); err != nil {
		t.Errorf("Close() on nil client error = %v", err)
	}
}

func TestNewSSEClientValidation(t *testing.T) {
	_, err := NewSSEClient("")
	if err == nil {
		t.Error("NewSSEClient('') should error")
	}

	client, err := NewSSEClient("https://example.com/mcp")
	if err != nil {
		t.Fatalf("NewSSEClient() error = %v", err)
	}
	if client.url != "https://example.com/mcp" {
		t.Errorf("url = %q, want https://example.com/mcp", client.url)
	}
}

func TestSSEClientClose(t *testing.T) {
	client, _ := NewSSEClient("https://example.com")
	if err := client.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestManagerGetConnNotConnected(t *testing.T) {
	m := NewManager(map[string]ServerConfig{
		"s1": {Command: "node"},
	})
	_, err := m.getConn("s1")
	if err == nil {
		t.Error("getConn() should error when not connected")
	}
}

func TestManagerListToolsNotConnected(t *testing.T) {
	m := NewManager(map[string]ServerConfig{})
	_, err := m.ListTools(context.Background(), "nonexistent")
	if err == nil {
		t.Error("ListTools() should error for non-connected server")
	}
}

func TestManagerCallToolNotConnected(t *testing.T) {
	m := NewManager(map[string]ServerConfig{})
	_, err := m.CallTool(context.Background(), "nonexistent", "tool", nil)
	if err == nil {
		t.Error("CallTool() should error for non-connected server")
	}
}

func TestManagerConnectTimeout(t *testing.T) {
	m := NewManager(map[string]ServerConfig{
		"slow": {Command: "sleep", Args: []string{"999"}},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// This should timeout during Initialize (server doesn't speak MCP)
	_, err := m.Connect(ctx, "slow")
	if err == nil {
		t.Error("Connect() should timeout/error for non-MCP server")
	}
}

func TestJSONRPCErrorFormat(t *testing.T) {
	e := &jsonRPCError{Code: -32600, Message: "Invalid Request"}
	want := "JSON-RPC error -32600: Invalid Request"
	if e.Error() != want {
		t.Errorf("Error() = %q, want %q", e.Error(), want)
	}
}
