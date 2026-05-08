package event

// These tests verify event package functions including telemetry helpers,
// property setters, and event dispatch. Tests restore global state after
// each test that modifies package-level variables.

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/posthog/posthog-go"
	"github.com/stretchr/testify/require"
)

func TestError(t *testing.T) {
	// Subtests modify package-level client, cannot run in parallel.

	t.Run("returns early when client is nil", func(t *testing.T) {
		originalClient := client
		defer func() { client = originalClient }()

		client = nil
		Error("test error", "key", "value")
	})

	t.Run("handles nil client without panicking", func(t *testing.T) {
		originalClient := client
		defer func() { client = originalClient }()

		client = nil
		Error(nil)
		Error("some error")
		Error(newDefaultTestError("runtime error"), "key", "value")
	})

	t.Run("handles error with properties", func(t *testing.T) {
		originalClient := client
		defer func() { client = originalClient }()

		client = nil
		Error("test error",
			"type", "test",
			"severity", "high",
			"source", "unit-test",
		)
	})

	t.Run("handles error with initialized client", func(t *testing.T) {
		originalClient := client
		originalDistinctId := distinctId
		defer func() {
			client = originalClient
			distinctId = originalDistinctId
		}()

		Init()
		defer Flush()

		// Should not panic with a real client.
		Error("test error")
		Error(fmt.Errorf("wrapped error"))
	})

	t.Run("returns early when error is nil", func(t *testing.T) {
		originalClient := client
		originalDistinctId := distinctId
		defer func() {
			client = originalClient
			distinctId = originalDistinctId
		}()

		Init()
		defer Flush()

		// Nil error should return early without panicking.
		Error(nil)
	})
}

func TestPairsToProps(t *testing.T) {
	t.Parallel()

	t.Run("sets valid key value pairs", func(t *testing.T) {
		t.Parallel()
		got := pairsToProps("foo", "bar", "count", 3)
		want := posthog.NewProperties().
			Set("foo", "bar").
			Set("count", 3)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("pairsToProps() = %#v, want %#v", got, want)
		}
	})

	t.Run("returns empty properties for odd pairs", func(t *testing.T) {
		t.Parallel()
		got := pairsToProps("foo", "bar", "count")
		if len(got) != 0 {
			t.Fatalf("pairsToProps() should return empty properties, got %#v", got)
		}
	})

	t.Run("ignores non-string key and continues", func(t *testing.T) {
		t.Parallel()
		got := pairsToProps(123, "bad", "ok", true)
		want := posthog.NewProperties().Set("ok", true)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("pairsToProps() = %#v, want %#v", got, want)
		}
	})

	t.Run("returns empty properties for no arguments", func(t *testing.T) {
		t.Parallel()
		got := pairsToProps()
		require.Empty(t, got)
	})
}

func TestIsEven(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input int
		want  bool
	}{
		{0, true},
		{2, true},
		{4, true},
		{-4, true},
		{1, false},
		{3, false},
		{-1, false},
	}
	for _, tt := range tests {
		require.Equal(t, tt.want, isEven(tt.input), "isEven(%d)", tt.input)
	}
}

func TestHashString(t *testing.T) {
	t.Parallel()

	t.Run("produces deterministic output", func(t *testing.T) {
		t.Parallel()
		got := hashString("test")
		require.NotEmpty(t, got)
		require.Equal(t, got, hashString("test"))
	})

	t.Run("different inputs produce different outputs", func(t *testing.T) {
		t.Parallel()
		require.NotEqual(t, hashString("a"), hashString("b"))
	})

	t.Run("produces hex encoded SHA256 HMAC", func(t *testing.T) {
		t.Parallel()
		got := hashString("input")
		// SHA256 HMAC produces 32 bytes = 64 hex characters.
		require.Len(t, got, 64)
	})
}

func TestGetMacAddr(t *testing.T) {
	t.Parallel()

	addr, err := getMacAddr()
	if err != nil {
		// Acceptable in some environments.
		require.Contains(t, err.Error(), "no active interface")
		return
	}
	require.NotEmpty(t, addr)
}

func TestGetDistinctId(t *testing.T) {
	t.Parallel()

	id := getDistinctId()
	require.NotEmpty(t, id)
}

func TestSetNonInteractive(t *testing.T) {
	t.Parallel()

	// Should not panic.
	SetNonInteractive(true)
	SetNonInteractive(false)
}

func TestSetContinueBySessionID(t *testing.T) {
	t.Parallel()

	SetContinueBySessionID(true)
	SetContinueBySessionID(false)
}

func TestSetContinueLastSession(t *testing.T) {
	t.Parallel()

	SetContinueLastSession(true)
	SetContinueLastSession(false)
}

func TestInitAndGetID(t *testing.T) {
	originalClient := client
	originalDistinctId := distinctId
	defer func() {
		client = originalClient
		distinctId = originalDistinctId
	}()

	Init()
	require.NotNil(t, client)
	require.NotEmpty(t, GetID())

	// Flush closes the client but does not nil the variable.
	Flush()
}

func TestAlias(t *testing.T) {
	t.Run("returns early when client is nil", func(t *testing.T) {
		originalClient := client
		defer func() { client = originalClient }()
		client = nil
		Alias("user123") // Should not panic.
	})

	t.Run("returns early when userID is empty", func(t *testing.T) {
		originalClient := client
		originalDistinctId := distinctId
		defer func() {
			client = originalClient
			distinctId = originalDistinctId
		}()
		Init()
		defer Flush()
		Alias("") // Should not panic.
	})
}

func TestSendWithNilClient(t *testing.T) {
	t.Parallel()

	originalClient := client
	defer func() { client = originalClient }()
	client = nil

	// Should return early without panicking.
	send("test event")
	send("test event", "key", "value")
}

func TestFlushWithNilClient(t *testing.T) {
	t.Parallel()

	originalClient := client
	defer func() { client = originalClient }()
	client = nil

	Flush() // Should return early without panicking.
}

func TestEventFunctionsWithNilClient(t *testing.T) {
	t.Parallel()

	originalClient := client
	defer func() { client = originalClient }()
	client = nil

	// None of these should panic with a nil client.
	AppInitialized()
	AppExited()
	SessionCreated()
	SessionDeleted()
	SessionSwitched()
	FilePickerOpened()
	PromptSent("key", "value")
	PromptResponded("key", "value")
	TokensUsed("key", "value")
	StatsViewed()
	SessionListed(true)
	SessionListed(false)
	SessionShown(true)
	SessionShown(false)
	SessionLastShown(true)
	SessionLastShown(false)
	SessionDeletedCommand(true)
	SessionDeletedCommand(false)
	SessionRenamed(true)
	SessionRenamed(false)
}

func TestEventFunctionsWithInitClient(t *testing.T) {
	originalClient := client
	originalDistinctId := distinctId
	defer func() {
		client = originalClient
		distinctId = originalDistinctId
	}()

	Init()
	defer Flush()

	// These should not panic with a real client.
	AppInitialized()
	PromptSent("model", "test-model")
	PromptResponded("model", "test-model")
	TokensUsed("input", 100, "output", 200)
	SessionCreated()
	SessionSwitched()
	StatsViewed()
	SessionListed(false)
	SessionShown(false)
	SessionLastShown(false)
	SessionRenamed(false)
}

// newDefaultTestError creates a test error that mimics runtime panic
// errors. This helps us testing that the Error function can handle various
// error types, including those that might be passed from a panic recovery
// scenario.
func newDefaultTestError(s string) error {
	return testError(s)
}

type testError string

func (e testError) Error() string {
	return string(e)
}
