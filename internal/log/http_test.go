package log

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHTTPRoundTripLogger(t *testing.T) {
	// Create a test server that returns a 500 error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Custom-Header", "test-value")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Internal server error", "code": 500}`))
	}))
	defer server.Close()

	// Create HTTP client with logging
	client := NewHTTPClient()

	// Make a request
	req, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		server.URL,
		strings.NewReader(`{"test": "data"}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret-token")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", resp.StatusCode)
	}
}

func TestFormatHeaders(t *testing.T) {
	headers := http.Header{
		"Content-Type":  []string{"application/json"},
		"Authorization": []string{"Bearer secret-token"},
		"X-API-Key":     []string{"api-key-123"},
		"User-Agent":    []string{"test-agent"},
	}

	formatted := formatHeaders(headers)

	// Check that sensitive headers are redacted
	if formatted["Authorization"][0] != "[REDACTED]" {
		t.Error("Authorization header should be redacted")
	}
	if formatted["X-API-Key"][0] != "[REDACTED]" {
		t.Error("X-API-Key header should be redacted")
	}

	// Check that non-sensitive headers are preserved
	if formatted["Content-Type"][0] != "application/json" {
		t.Error("Content-Type header should be preserved")
	}
	if formatted["User-Agent"][0] != "test-agent" {
		t.Error("User-Agent header should be preserved")
	}
}

func TestBodyToString(t *testing.T) {
	t.Run("nil body returns empty", func(t *testing.T) {
		require.Equal(t, "", bodyToString(nil))
	})

	t.Run("json body pretty-printed", func(t *testing.T) {
		rc := io.NopCloser(strings.NewReader(`{"key":"value"}`))
		result := bodyToString(rc)
		require.Contains(t, result, `"key"`)
		require.Contains(t, result, `"value"`)
	})

	t.Run("plain text returns as-is", func(t *testing.T) {
		rc := io.NopCloser(strings.NewReader("plain text"))
		result := bodyToString(rc)
		require.Equal(t, "plain text", result)
	})
}

func TestDrainBody(t *testing.T) {
	t.Run("nil returns NoBody", func(t *testing.T) {
		r1, r2, err := drainBody(nil)
		require.NoError(t, err)
		require.Equal(t, http.NoBody, r1)
		require.Equal(t, http.NoBody, r2)
	})

	t.Run("NoBody returns NoBody", func(t *testing.T) {
		r1, r2, err := drainBody(http.NoBody)
		require.NoError(t, err)
		require.Equal(t, http.NoBody, r1)
		require.Equal(t, http.NoBody, r2)
	})

	t.Run("drains and returns readable bodies", func(t *testing.T) {
		rc := io.NopCloser(strings.NewReader("test data"))
		r1, r2, err := drainBody(rc)
		require.NoError(t, err)
		b1, _ := io.ReadAll(r1)
		b2, _ := io.ReadAll(r2)
		require.Equal(t, "test data", string(b1))
		require.Equal(t, "test data", string(b2))
	})
}

func TestNewHTTPClient(t *testing.T) {
	client := NewHTTPClient()
	require.NotNil(t, client)
	require.NotNil(t, client.Transport)
	_, ok := client.Transport.(*HTTPRoundTripLogger)
	require.True(t, ok, "Transport should be *HTTPRoundTripLogger")
}
