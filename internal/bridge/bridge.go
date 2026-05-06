// Package bridge manages MCP server connections for the Floyd harness.
//
// Bridge wraps the existing MCP-over-stdio transport into a reusable API
// with lifecycle management, health checking, and error recovery.
package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Tool represents a single MCP tool exposed by a server.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	InputSchema map[string]any `json:"inputSchema,omitempty"`
}

// ToolResult is the result of a tool invocation.
type ToolResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// ContentBlock represents a piece of content in a tool result.
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// ServerConfig defines how to connect to a single MCP server.
type ServerConfig struct {
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	URL     string            `json:"url,omitempty"`
}

// Transport returns the transport type: "stdio" or "sse".
func (sc ServerConfig) Transport() string {
	if sc.Command != "" {
		return "stdio"
	}
	if sc.URL != "" {
		return "sse"
	}
	return "stdio"
}

// Connection represents an active MCP server connection.
type Connection struct {
	Name      string
	Transport string
	Tools     []Tool

	mu      sync.RWMutex
	healthy bool
	client  MCPClient
	cancel  context.CancelFunc
}

// IsHealthy reports whether the connection is healthy.
func (c *Connection) IsHealthy() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.healthy
}

// Close shuts down the connection.
func (c *Connection) Close() error {
	if c.cancel != nil {
		c.cancel()
	}
	if c.client != nil {
		return c.client.Close()
	}
	return nil
}

// Manager manages all MCP server connections.
type Manager struct {
	mu    sync.RWMutex
	conns map[string]*Connection
	cfg   map[string]ServerConfig
}

// NewManager creates a bridge manager from server configurations.
func NewManager(cfg map[string]ServerConfig) *Manager {
	return &Manager{
		conns: make(map[string]*Connection),
		cfg:   cfg,
	}
}

// Config returns the server configurations.
func (m *Manager) Config() map[string]ServerConfig {
	return m.cfg
}

// Connect establishes a connection to a named MCP server.
func (m *Manager) Connect(ctx context.Context, name string) (*Connection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Already connected?
	if conn, ok := m.conns[name]; ok {
		return conn, nil
	}

	sc, ok := m.cfg[name]
	if !ok {
		return nil, fmt.Errorf("bridge: server %q not configured", name)
	}

	var client MCPClient
	var err error

	switch sc.Transport() {
	case "stdio":
		client, err = NewStdioClient(ctx, sc.Command, sc.Args, sc.Env)
	case "sse":
		client, err = NewSSEClient(sc.URL)
	default:
		return nil, fmt.Errorf("bridge: unknown transport for %q", name)
	}

	if err != nil {
		return nil, fmt.Errorf("bridge: connect %q: %w", name, err)
	}

	// Initialize
	initCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := client.Initialize(initCtx); err != nil {
		client.Close()
		return nil, fmt.Errorf("bridge: initialize %q: %w", name, err)
	}

	// Discover tools
	tools, err := client.ListTools(initCtx)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("bridge: list tools %q: %w", name, err)
	}

	connCtx, connCancel := context.WithCancel(ctx)
	conn := &Connection{
		Name:      name,
		Transport: sc.Transport(),
		Tools:     tools,
		healthy:   true,
		client:    client,
		cancel:    connCancel,
	}

	m.conns[name] = conn

	// Start health monitor
	go m.monitor(connCtx, conn)

	return conn, nil
}

// ListTools returns all tools from a connected server.
func (m *Manager) ListTools(ctx context.Context, name string) ([]Tool, error) {
	conn, err := m.getConn(name)
	if err != nil {
		return nil, err
	}
	return conn.Tools, nil
}

// CallTool invokes a tool on a connected server.
func (m *Manager) CallTool(ctx context.Context, name, tool string, args map[string]any) (*ToolResult, error) {
	conn, err := m.getConn(name)
	if err != nil {
		return nil, err
	}
	if !conn.IsHealthy() {
		return nil, fmt.Errorf("bridge: server %q is unhealthy", name)
	}
	return conn.client.CallTool(ctx, tool, args)
}

// Shutdown gracefully shuts down all connections.
func (m *Manager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var firstErr error
	for name, conn := range m.conns {
		if err := conn.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("bridge: shutdown %q: %w", name, err)
		}
		delete(m.conns, name)
	}
	return firstErr
}

// ConnectionNames returns names of all active connections.
func (m *Manager) ConnectionNames() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	names := make([]string, 0, len(m.conns))
	for n := range m.conns {
		names = append(names, n)
	}
	return names
}

func (m *Manager) getConn(name string) (*Connection, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	conn, ok := m.conns[name]
	if !ok {
		return nil, fmt.Errorf("bridge: server %q not connected", name)
	}
	return conn, nil
}

func (m *Manager) monitor(ctx context.Context, conn *Connection) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			tools, err := conn.client.ListTools(pingCtx)
			cancel()
			conn.mu.Lock()
			if err != nil {
				conn.healthy = false
			} else {
				conn.healthy = true
				conn.Tools = tools
			}
			conn.mu.Unlock()
		}
	}
}

// LoadConfigFromMap converts a raw JSON map (from crush.json) to ServerConfig map.
func LoadConfigFromMap(raw map[string]json.RawMessage) (map[string]ServerConfig, error) {
	result := make(map[string]ServerConfig, len(raw))
	for name, data := range raw {
		var sc ServerConfig
		if err := json.Unmarshal(data, &sc); err != nil {
			return nil, fmt.Errorf("bridge: parse config for %q: %w", name, err)
		}
		result[name] = sc
	}
	return result, nil
}
