package message

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPromptWithTextAttachments(t *testing.T) {
	t.Parallel()

	t.Run("returns prompt unchanged with no attachments", func(t *testing.T) {
		t.Parallel()
		result := PromptWithTextAttachments("hello", nil)
		require.Equal(t, "hello", result)
	})

	t.Run("returns prompt unchanged with only image attachments", func(t *testing.T) {
		t.Parallel()
		attachments := []Attachment{
			{MimeType: "image/png", Content: []byte("png-data")},
		}
		result := PromptWithTextAttachments("describe this", attachments)
		require.Equal(t, "describe this", result)
	})

	t.Run("wraps text attachments in file tags", func(t *testing.T) {
		t.Parallel()
		attachments := []Attachment{
			{
				FilePath: "/path/to/file.txt",
				MimeType: "text/plain",
				Content:  []byte("file contents here"),
			},
		}
		result := PromptWithTextAttachments("review this", attachments)
		require.Contains(t, result, "review this")
		require.Contains(t, result, "<system_info>")
		require.Contains(t, result, `<file path='/path/to/file.txt'>`)
		require.Contains(t, result, "file contents here")
		require.Contains(t, result, "</file>")
	})

	t.Run("wraps text attachment without filepath", func(t *testing.T) {
		t.Parallel()
		attachments := []Attachment{
			{
				MimeType: "text/plain",
				Content:  []byte("some content"),
			},
		}
		result := PromptWithTextAttachments("look at this", attachments)
		require.Contains(t, result, "<file>")
		require.Contains(t, result, "some content")
	})

	t.Run("multiple text attachments all included", func(t *testing.T) {
		t.Parallel()
		attachments := []Attachment{
			{
				FilePath: "/a.txt",
				MimeType: "text/plain",
				Content:  []byte("aaa"),
			},
			{
				FilePath: "/b.txt",
				MimeType: "text/plain",
				Content:  []byte("bbb"),
			},
		}
		result := PromptWithTextAttachments("check these", attachments)
		require.Contains(t, result, "aaa")
		require.Contains(t, result, "bbb")
		// Only one system_info header.
		require.Equal(t, 1, countSubstring(result, "<system_info>"))
	})

	t.Run("mixes text and image attachments", func(t *testing.T) {
		t.Parallel()
		attachments := []Attachment{
			{
				FilePath: "/readme.txt",
				MimeType: "text/plain",
				Content:  []byte("readme content"),
			},
			{
				MimeType: "image/png",
				Content:  []byte("png-bytes"),
			},
		}
		result := PromptWithTextAttachments("analyze", attachments)
		require.Contains(t, result, "readme content")
		// image attachment should NOT appear as a file.
		require.NotContains(t, result, "png-bytes")
	})
}

func countSubstring(s, sub string) int {
	return strings.Count(s, sub)
}
