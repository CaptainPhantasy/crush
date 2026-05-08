package stringext

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCapitalize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "empty string", input: "", expected: ""},
		{name: "single lowercase", input: "hello", expected: "Hello"},
		{name: "single uppercase", input: "Hello", expected: "Hello"},
		{name: "all caps", input: "HELLO", expected: "Hello"},
		{name: "two words", input: "hello world", expected: "Hello World"},
		{name: "already capitalized", input: "Go Lang", expected: "Go Lang"},
		{name: "with numbers", input: "foo123 bar", expected: "Foo123 Bar"},
		{name: "single char", input: "a", expected: "A"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.expected, Capitalize(tt.input))
		})
	}
}

func TestNormalizeSpace(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "empty string", input: "", expected: ""},
		{name: "already clean", input: "hello world", expected: "hello world"},
		{name: "windows line endings", input: "line1\r\nline2", expected: "line1\nline2"},
		{name: "multiple windows line endings", input: "a\r\nb\r\nc", expected: "a\nb\nc"},
		{name: "tabs to spaces", input: "col1\tcol2", expected: "col1    col2"},
		{name: "leading whitespace", input: "  hello", expected: "hello"},
		{name: "trailing whitespace", input: "hello  ", expected: "hello"},
		{name: "leading and trailing", input: "  hello  ", expected: "hello"},
		{name: "mixed", input: "\tline1\r\n\tline2  ", expected: "line1\n    line2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.expected, NormalizeSpace(tt.input))
		})
	}
}
