package log

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInitialized(t *testing.T) {
	// Before Setup, Initialized should return false.
	require.False(t, Initialized())
}

func TestSetup(t *testing.T) {
	dir := t.TempDir()
	logFile := dir + "/crush.log"

	Setup(logFile, false)

	require.True(t, Initialized())

	// Calling Setup again should be a no-op (sync.Once).
	Setup(logFile, false)
	require.True(t, Initialized())

	// Lumberjack creates the log file lazily on first write.
	// The key assertion is that Initialized() returns true after Setup.
	require.True(t, Initialized())
}

func TestRecoverPanic(t *testing.T) {

	// RecoverPanic MUST be called from within a defer.
	func() {
		defer RecoverPanic("test-panic", nil)
		panic("kaboom")
	}()

	// A panic log file should have been created in the working dir
	// with the name crush-panic-test-panic-<timestamp>.log.
	entries, err := os.ReadDir(".")
	require.NoError(t, err)

	found := false
	for _, e := range entries {
		if len(e.Name()) > len("crush-panic-test-panic-") &&
			e.Name()[:len("crush-panic-test-panic-")] == "crush-panic-test-panic-" {
			found = true
			// Verify file content
			data, err := os.ReadFile(e.Name())
			require.NoError(t, err)
			require.Contains(t, string(data), "Panic in test-panic: kaboom")
			require.Contains(t, string(data), "Stack Trace:")
			// Clean up
			os.Remove(e.Name())
		}
	}
	require.True(t, found, "panic log file should exist")
}
