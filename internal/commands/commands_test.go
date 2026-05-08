package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadFromSource_NonExistentDir(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "does-not-exist")

	cmds, err := loadFromSource(commandSource{path: dir, prefix: userCommandPrefix})
	require.NoError(t, err)
	require.Empty(t, cmds)

	// directory must NOT have been created
	_, statErr := os.Stat(dir)
	require.True(t, os.IsNotExist(statErr))
}

func TestLoadFromSource_ExistingDir(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hello.md"), []byte("say hello"), 0o644))

	cmds, err := loadFromSource(commandSource{path: dir, prefix: userCommandPrefix})
	require.NoError(t, err)
	require.Len(t, cmds, 1)
	require.Equal(t, "user:hello", cmds[0].ID)
	require.Equal(t, "say hello", cmds[0].Content)
}

func TestLoadAll_MixedSources(t *testing.T) {
	t.Parallel()

	existing := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(existing, "cmd.md"), []byte("content"), 0o644))

	missing := filepath.Join(t.TempDir(), "nope")

	cmds, err := loadAll([]commandSource{
		{path: existing, prefix: userCommandPrefix},
		{path: missing, prefix: projectCommandPrefix},
	})
	require.NoError(t, err)
	require.Len(t, cmds, 1)
	require.Equal(t, "user:cmd", cmds[0].ID)
}

func TestNamedArgPattern(t *testing.T) {
	t.Parallel()

	tests := []struct {
		content string
		want    []string
	}{
		{"", nil},
		{"no args here", nil},
		{"use $ARG1 and $ARG2", []string{"ARG1", "ARG2"}},
		{"$FOO $BAR $BAZ", []string{"FOO", "BAR", "BAZ"}},
		{"$lower is not matched, but $UPPER is", []string{"UPPER"}},
		{"$VALID $VALID duplicate", []string{"VALID"}},
		{"no match for $9start", nil},
	}

	for _, tt := range tests {
		t.Run(tt.content, func(t *testing.T) {
			t.Parallel()
			got := extractArgNames(tt.content)
			gotIDs := make([]string, len(got))
			for i, a := range got {
				gotIDs[i] = a.ID
			}
			if tt.want == nil {
				require.Nil(t, got)
			} else {
				require.Equal(t, tt.want, gotIDs)
			}
		})
	}
}

func TestIsMarkdownFile(t *testing.T) {
	t.Parallel()

	require.True(t, isMarkdownFile("README.md"))
	require.True(t, isMarkdownFile("HELLO.MD"))
	require.True(t, isMarkdownFile("file.Md"))
	require.False(t, isMarkdownFile("script.js"))
	require.False(t, isMarkdownFile("data.json"))
	require.False(t, isMarkdownFile(""))
}

func TestBuildCommandID(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub", "nested"), 0o755))
	path := filepath.Join(dir, "sub", "nested", "hello.md")
	require.NoError(t, os.WriteFile(path, []byte("content"), 0o644))

	got := buildCommandID(path, dir, "user:")
	require.Equal(t, "user:sub:nested:hello", got)
}

func TestExtractArgNames(t *testing.T) {
	t.Parallel()

	t.Run("single arg", func(t *testing.T) {
		t.Parallel()
		args := extractArgNames("Run $COMMAND")
		require.Len(t, args, 1)
		require.Equal(t, "COMMAND", args[0].ID)
		require.True(t, args[0].Required)
	})

	t.Run("no args", func(t *testing.T) {
		t.Parallel()
		args := extractArgNames("no arguments")
		require.Nil(t, args)
	})
}
