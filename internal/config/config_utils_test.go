package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPtrValOr(t *testing.T) {
	t.Parallel()

	t.Run("returns default when nil", func(t *testing.T) {
		t.Parallel()
		result := ptrValOr[int](nil, 42)
		require.Equal(t, 42, result)
	})

	t.Run("returns dereferenced value when non-nil", func(t *testing.T) {
		t.Parallel()
		v := 99
		result := ptrValOr[int](&v, 42)
		require.Equal(t, 99, result)
	})

	t.Run("works with string type", func(t *testing.T) {
		t.Parallel()
		result := ptrValOr[string](nil, "default")
		require.Equal(t, "default", result)

		s := "explicit"
		result = ptrValOr[string](&s, "default")
		require.Equal(t, "explicit", result)
	})

	t.Run("works with time.Duration", func(t *testing.T) {
		t.Parallel()
		result := ptrValOr[time.Duration](nil, 5*time.Second)
		require.Equal(t, 5*time.Second, result)

		d := 10 * time.Second
		result = ptrValOr[time.Duration](&d, 5*time.Second)
		require.Equal(t, 10*time.Second, result)
	})

	t.Run("works with bool type", func(t *testing.T) {
		t.Parallel()
		result := ptrValOr[bool](nil, true)
		require.True(t, result)

		f := false
		result = ptrValOr[bool](&f, true)
		require.False(t, result)
	})
}

func TestSelectedModelType_String(t *testing.T) {
	t.Parallel()

	require.Equal(t, "large", SelectedModelTypeLarge.String())
	require.Equal(t, "small", SelectedModelTypeSmall.String())
	require.Equal(t, "custom", SelectedModelType("custom").String())
}

func TestMCPs_Sorted(t *testing.T) {
	t.Parallel()

	t.Run("empty map", func(t *testing.T) {
		t.Parallel()
		m := MCPs{}
		sorted := m.Sorted()
		require.NotNil(t, sorted)
		require.Len(t, sorted, 0)
	})

	t.Run("sorts by name ascending", func(t *testing.T) {
		t.Parallel()
		m := MCPs{
			"zulu":  MCPConfig{Command: "z"},
			"alpha": MCPConfig{Command: "a"},
			"mike":  MCPConfig{Command: "m"},
		}
		sorted := m.Sorted()
		require.Len(t, sorted, 3)
		require.Equal(t, "alpha", sorted[0].Name)
		require.Equal(t, "mike", sorted[1].Name)
		require.Equal(t, "zulu", sorted[2].Name)
		// Verify MCP configs are preserved
		require.Equal(t, "a", sorted[0].MCP.Command)
		require.Equal(t, "m", sorted[1].MCP.Command)
		require.Equal(t, "z", sorted[2].MCP.Command)
	})

	t.Run("single entry", func(t *testing.T) {
		t.Parallel()
		m := MCPs{"only": MCPConfig{Command: "cmd"}}
		sorted := m.Sorted()
		require.Len(t, sorted, 1)
		require.Equal(t, "only", sorted[0].Name)
		require.Equal(t, "cmd", sorted[0].MCP.Command)
	})
}

func TestLSPs_Sorted(t *testing.T) {
	t.Parallel()

	t.Run("empty map", func(t *testing.T) {
		t.Parallel()
		l := LSPs{}
		sorted := l.Sorted()
		require.NotNil(t, sorted)
		require.Len(t, sorted, 0)
	})

	t.Run("sorts by name ascending", func(t *testing.T) {
		t.Parallel()
		l := LSPs{
			"gopls":      LSPConfig{Command: "gopls"},
			"typescript": LSPConfig{Command: "typescript-language-server"},
			"rust":       LSPConfig{Command: "rust-analyzer"},
		}
		sorted := l.Sorted()
		require.Len(t, sorted, 3)
		require.Equal(t, "gopls", sorted[0].Name)
		require.Equal(t, "rust", sorted[1].Name)
		require.Equal(t, "typescript", sorted[2].Name)
	})
}

func TestCompletions_Limits(t *testing.T) {
	t.Parallel()

	t.Run("defaults when nil", func(t *testing.T) {
		t.Parallel()
		c := Completions{}
		depth, items := c.Limits()
		require.Equal(t, 0, depth)
		require.Equal(t, 0, items)
	})

	t.Run("returns configured values", func(t *testing.T) {
		t.Parallel()
		d := 5
		i := 100
		c := Completions{MaxDepth: &d, MaxItems: &i}
		depth, items := c.Limits()
		require.Equal(t, 5, depth)
		require.Equal(t, 100, items)
	})
}

func TestToolLs_Limits(t *testing.T) {
	t.Parallel()

	t.Run("defaults when nil", func(t *testing.T) {
		t.Parallel()
		tl := ToolLs{}
		depth, items := tl.Limits()
		require.Equal(t, 0, depth)
		require.Equal(t, 0, items)
	})

	t.Run("returns configured values", func(t *testing.T) {
		t.Parallel()
		d := 3
		i := 50
		tl := ToolLs{MaxDepth: &d, MaxItems: &i}
		depth, items := tl.Limits()
		require.Equal(t, 3, depth)
		require.Equal(t, 50, items)
	})
}

func TestToolGrep_GetTimeout(t *testing.T) {
	t.Parallel()

	t.Run("default when nil", func(t *testing.T) {
		t.Parallel()
		tg := ToolGrep{}
		timeout := tg.GetTimeout()
		require.Equal(t, 5*time.Second, timeout)
	})

	t.Run("returns configured timeout", func(t *testing.T) {
		t.Parallel()
		d := 30 * time.Second
		tg := ToolGrep{Timeout: &d}
		timeout := tg.GetTimeout()
		require.Equal(t, 30*time.Second, timeout)
	})
}
