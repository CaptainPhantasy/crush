package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
)

// SSEClient communicates with an MCP server over HTTP+SSE.
type SSEClient struct {
	url    string
	client *http.Client
	nextID atomic.Int64
	mu     sync.Mutex
}

// NewSSEClient creates a client for a remote MCP server.
func NewSSEClient(url string) (*SSEClient, error) {
	if url == "" {
		return nil, fmt.Errorf("bridge/sse: url is required")
	}
	return &SSEClient{
		url:    url,
		client: &http.Client{},
	}, nil
}

// Initialize performs the MCP handshake over HTTP.
func (c *SSEClient) Initialize(ctx context.Context) error {
	params := initializeParams{
		ProtocolVersion: "2024-11-05",
		Capabilities:    map[string]any{},
		ClientInfo: struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}{Name: "floyd-bridge", Version: "1.0"},
	}
	_, err := c.call(ctx, "initialize", params)
	return err
}

// ListTools discovers available tools.
func (c *SSEClient) ListTools(ctx context.Context) ([]Tool, error) {
	raw, err := c.call(ctx, "tools/list", nil)
	if err != nil {
		return nil, err
	}
	var result toolsListResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("bridge/sse: unmarshal tools: %w", err)
	}
	return result.Tools, nil
}

// CallTool invokes a tool over HTTP.
func (c *SSEClient) CallTool(ctx context.Context, name string, args map[string]any) (*ToolResult, error) {
	params := toolCallParams{
		Name:      name,
		Arguments: args,
	}
	raw, err := c.call(ctx, "tools/call", params)
	if err != nil {
		return nil, err
	}
	var result ToolResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("bridge/sse: unmarshal result: %w", err)
	}
	return &result, nil
}

// Close is a no-op for HTTP clients.
func (c *SSEClient) Close() error {
	c.client.CloseIdleConnections()
	return nil
}

func (c *SSEClient) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := c.nextID.Add(1)
	req := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("bridge/sse: marshal: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("bridge/sse: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("bridge/sse: post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("bridge/sse: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var rpcResp jsonRPCResponse
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return nil, fmt.Errorf("bridge/sse: decode: %w", err)
	}

	if rpcResp.Error != nil {
		return nil, rpcResp.Error
	}

	return rpcResp.Result, nil
}
