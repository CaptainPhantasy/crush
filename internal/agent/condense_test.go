package agent

import (
	"testing"

	"charm.land/fantasy"
)

// --- EstimateTokens ---

func TestEstimateTokens_ToolResultText(t *testing.T) {
	msgs := []fantasy.Message{
		{
			Role: fantasy.MessageRoleTool,
			Content: []fantasy.MessagePart{
				fantasy.ToolResultPart{
					ToolCallID: "tc-1",
					Output:     fantasy.ToolResultOutputContentText{Text: string(make([]byte, 400))},
				},
			},
		},
	}
	got := EstimateTokens(msgs)
	if got != 100 { // 400 / 4
		t.Errorf("EstimateTokens(toolResult) = %d, want 100", got)
	}
}

func TestEstimateTokens_TextPart(t *testing.T) {
	msgs := []fantasy.Message{
		{
			Role: fantasy.MessageRoleUser,
			Content: []fantasy.MessagePart{
				fantasy.TextPart{Text: string(make([]byte, 800))},
			},
		},
	}
	got := EstimateTokens(msgs)
	if got != 200 { // 800 / 4
		t.Errorf("EstimateTokens(textPart) = %d, want 200", got)
	}
}

func TestEstimateTokens_SystemMessageOverhead(t *testing.T) {
	msgs := []fantasy.Message{
		{
			Role:    fantasy.MessageRoleSystem,
			Content: []fantasy.MessagePart{},
		},
	}
	got := EstimateTokens(msgs)
	if got != systemMessageTokenEstimate {
		t.Errorf("EstimateTokens(systemMsg) = %d, want %d", got, systemMessageTokenEstimate)
	}
}

func TestEstimateTokens_Empty(t *testing.T) {
	got := EstimateTokens(nil)
	if got != 0 {
		t.Errorf("EstimateTokens(nil) = %d, want 0", got)
	}
}

// --- clampContextWindow ---

func TestClampContextWindow_ZeroValue(t *testing.T) {
	got := clampContextWindow(0)
	if got != defaultContextWindow {
		t.Errorf("clampContextWindow(0) = %d, want %d", got, defaultContextWindow)
	}
}

func TestClampContextWindow_NegativeValue(t *testing.T) {
	got := clampContextWindow(-100)
	if got != defaultContextWindow {
		t.Errorf("clampContextWindow(-100) = %d, want %d", got, defaultContextWindow)
	}
}

func TestClampContextWindow_OverMax(t *testing.T) {
	got := clampContextWindow(500_000)
	if got != maxContextWindow {
		t.Errorf("clampContextWindow(500000) = %d, want %d", got, maxContextWindow)
	}
}

func TestClampContextWindow_ValidValue(t *testing.T) {
	got := clampContextWindow(100_000)
	if got != 100_000 {
		t.Errorf("clampContextWindow(100000) = %d, want 100000", got)
	}
}

// --- CondenseToolOutputs ---

func TestCondenseToolOutputs_NoOpWhenUnderThreshold(t *testing.T) {
	msgs := []fantasy.Message{
		{
			Role: fantasy.MessageRoleTool,
			Content: []fantasy.MessagePart{
				fantasy.ToolResultPart{
					ToolCallID: "tc-1",
					Output:     fantasy.ToolResultOutputContentText{Text: "short output"},
				},
			},
		},
	}
	original := msgs[0].Content[0].(fantasy.ToolResultPart).Output.(fantasy.ToolResultOutputContentText).Text
	CondenseToolOutputs(msgs, 120_000)
	after := msgs[0].Content[0].(fantasy.ToolResultPart).Output.(fantasy.ToolResultOutputContentText).Text
	if after != original {
		t.Error("CondenseToolOutputs modified messages that were under threshold")
	}
}

func TestCondenseToolOutputs_CompactsOlderMessages(t *testing.T) {
	// Build 10 tool messages, each with ~8000 chars (~2000 tokens).
	// Total: ~20,000 tokens. With context window 10,000, threshold 85% = 8,500.
	// This exceeds threshold. Older 60% (messages 0-5) should be compacted.
	msgs := make([]fantasy.Message, 10)
	longText := string(make([]byte, 9000)) // 9000 chars = 2250 tokens > 2000 threshold
	for i := range msgs {
		msgs[i] = fantasy.Message{
			Role: fantasy.MessageRoleTool,
			Content: []fantasy.MessagePart{
				fantasy.ToolResultPart{
					ToolCallID: "tc-compacting",
					Output:     fantasy.ToolResultOutputContentText{Text: longText},
				},
			},
		}
	}

	CondenseToolOutputs(msgs, 10_000)

	// Check that older messages (0-5) were compacted.
	for i := 0; i < 6; i++ {
		text := msgs[i].Content[0].(fantasy.ToolResultPart).Output.(fantasy.ToolResultOutputContentText).Text
		if text == longText {
			t.Errorf("older message %d was not compacted", i)
		}
		if len(text) > olderCompactKeepBytes+500 { // Allow room for marker text.
			t.Errorf("older message %d not sufficiently compacted: %d bytes", i, len(text))
		}
	}
}

func TestCondenseToolOutputs_TruncatesRecentMessages(t *testing.T) {
	// Build 20 tool messages with ~40,000 chars each (~10,000 tokens).
	// Total: ~200,000 tokens. Context window 50,000, threshold 85% = 42,500.
	// Recent messages (60%-100%, indices 12-19) with >7500 tokens should be truncated.
	msgs := make([]fantasy.Message, 20)
	veryLongText := string(make([]byte, 40_000)) // 40,000 chars = 10,000 tokens
	for i := range msgs {
		msgs[i] = fantasy.Message{
			Role: fantasy.MessageRoleTool,
			Content: []fantasy.MessagePart{
				fantasy.ToolResultPart{
					ToolCallID: "tc-truncating",
					Output:     fantasy.ToolResultOutputContentText{Text: veryLongText},
				},
			},
		}
	}

	CondenseToolOutputs(msgs, 50_000)

	// Recent messages (12-19) should be truncated, not compacted with older marker.
	for i := 12; i < 20; i++ {
		text := msgs[i].Content[0].(fantasy.ToolResultPart).Output.(fantasy.ToolResultOutputContentText).Text
		if len(text) > recentTruncateKeepBytes+500 {
			t.Errorf("recent message %d not truncated: %d bytes", i, len(text))
		}
	}
}

func TestCondenseToolOutputs_NonToolMessagesUntouched(t *testing.T) {
	msgs := []fantasy.Message{
		{
			Role: fantasy.MessageRoleUser,
			Content: []fantasy.MessagePart{
				fantasy.TextPart{Text: string(make([]byte, 500_000))},
			},
		},
	}
	original := msgs[0].Content[0].(fantasy.TextPart).Text
	CondenseToolOutputs(msgs, 10_000)
	after := msgs[0].Content[0].(fantasy.TextPart).Text
	if after != original {
		t.Error("CondenseToolOutputs modified a non-tool message")
	}
}
