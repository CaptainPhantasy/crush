package message

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAttachment_IsText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		mimeType string
		want     bool
	}{
		{"text plain", "text/plain", true},
		{"text markdown", "text/markdown", true},
		{"text csv", "text/csv", true},
		{"image png", "image/png", false},
		{"application json", "application/json", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := Attachment{MimeType: tt.mimeType}
			require.Equal(t, tt.want, a.IsText())
		})
	}
}

func TestAttachment_IsImage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		mimeType string
		want     bool
	}{
		{"image png", "image/png", true},
		{"image jpeg", "image/jpeg", true},
		{"image gif", "image/gif", true},
		{"image webp", "image/webp", true},
		{"text plain", "text/plain", false},
		{"application", "application/octet-stream", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := Attachment{MimeType: tt.mimeType}
			require.Equal(t, tt.want, a.IsImage())
		})
	}
}

func TestContainsTextAttachment(t *testing.T) {
	t.Parallel()

	t.Run("returns false for empty slice", func(t *testing.T) {
		t.Parallel()
		require.False(t, ContainsTextAttachment(nil))
		require.False(t, ContainsTextAttachment([]Attachment{}))
	})

	t.Run("returns false when only images present", func(t *testing.T) {
		t.Parallel()
		attachments := []Attachment{
			{MimeType: "image/png"},
			{MimeType: "image/jpeg"},
		}
		require.False(t, ContainsTextAttachment(attachments))
	})

	t.Run("returns true when text attachment present", func(t *testing.T) {
		t.Parallel()
		attachments := []Attachment{
			{MimeType: "image/png"},
			{MimeType: "text/plain"},
		}
		require.True(t, ContainsTextAttachment(attachments))
	})

	t.Run("returns true when only text attachment", func(t *testing.T) {
		t.Parallel()
		attachments := []Attachment{
			{MimeType: "text/csv"},
		}
		require.True(t, ContainsTextAttachment(attachments))
	})
}
