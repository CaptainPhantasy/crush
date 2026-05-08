package message

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMessage_Content(t *testing.T) {
	t.Parallel()

	t.Run("returns text content when present", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{TextContent{Text: "hello"}}}
		require.Equal(t, "hello", m.Content().Text)
	})

	t.Run("returns empty when no text content", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ToolCall{ID: "tc1"}}}
		require.Equal(t, "", m.Content().Text)
	})

	t.Run("returns first text content", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			ToolCall{ID: "tc1"},
			TextContent{Text: "first"},
			TextContent{Text: "second"},
		}}
		require.Equal(t, "first", m.Content().Text)
	})
}

func TestMessage_ReasoningContent(t *testing.T) {
	t.Parallel()

	t.Run("returns reasoning when present", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{Thinking: "I think..."}}}
		require.Equal(t, "I think...", m.ReasoningContent().Thinking)
	})

	t.Run("returns zero value when absent", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{TextContent{Text: "hi"}}}
		require.Equal(t, "", m.ReasoningContent().Thinking)
	})
}

func TestMessage_ImageURLContent(t *testing.T) {
	t.Parallel()

	t.Run("returns all image URLs", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			ImageURLContent{URL: "http://a.png"},
			TextContent{Text: "text"},
			ImageURLContent{URL: "http://b.png"},
		}}
		result := m.ImageURLContent()
		require.Len(t, result, 2)
		require.Equal(t, "http://a.png", result[0].URL)
		require.Equal(t, "http://b.png", result[1].URL)
	})

	t.Run("returns empty slice when none", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{TextContent{Text: "hi"}}}
		require.Empty(t, m.ImageURLContent())
	})
}

func TestMessage_BinaryContent(t *testing.T) {
	t.Parallel()

	t.Run("returns all binary contents", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			BinaryContent{MIMEType: "image/png", Data: []byte{1, 2, 3}},
			BinaryContent{MIMEType: "text/plain", Data: []byte("hello")},
		}}
		result := m.BinaryContent()
		require.Len(t, result, 2)
		require.Equal(t, "image/png", result[0].MIMEType)
		require.Equal(t, "text/plain", result[1].MIMEType)
	})
}

func TestMessage_ToolCalls(t *testing.T) {
	t.Parallel()

	t.Run("returns all tool calls", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			ToolCall{ID: "tc1", Name: "bash"},
			TextContent{Text: "thinking"},
			ToolCall{ID: "tc2", Name: "edit"},
		}}
		result := m.ToolCalls()
		require.Len(t, result, 2)
		require.Equal(t, "tc1", result[0].ID)
		require.Equal(t, "tc2", result[1].ID)
	})
}

func TestMessage_ToolResults(t *testing.T) {
	t.Parallel()

	t.Run("returns all tool results", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			ToolResult{ToolCallID: "tc1", Content: "output1"},
			ToolResult{ToolCallID: "tc2", Content: "output2"},
		}}
		result := m.ToolResults()
		require.Len(t, result, 2)
		require.Equal(t, "tc1", result[0].ToolCallID)
		require.Equal(t, "tc2", result[1].ToolCallID)
	})
}

func TestMessage_IsFinished(t *testing.T) {
	t.Parallel()

	t.Run("true when finish part present", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{Finish{Reason: FinishReasonEndTurn}}}
		require.True(t, m.IsFinished())
	})

	t.Run("false when no finish part", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{TextContent{Text: "hi"}}}
		require.False(t, m.IsFinished())
	})
}

func TestMessage_FinishPart(t *testing.T) {
	t.Parallel()

	t.Run("returns finish when present", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{Finish{Reason: FinishReasonMaxTokens}}}
		fp := m.FinishPart()
		require.NotNil(t, fp)
		require.Equal(t, FinishReasonMaxTokens, fp.Reason)
	})

	t.Run("returns nil when absent", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{TextContent{Text: "hi"}}}
		require.Nil(t, m.FinishPart())
	})
}

func TestMessage_FinishReason(t *testing.T) {
	t.Parallel()

	t.Run("returns reason when finish present", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{Finish{Reason: FinishReasonToolUse}}}
		require.Equal(t, FinishReasonToolUse, m.FinishReason())
	})

	t.Run("returns empty when no finish", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		require.Equal(t, FinishReason(""), m.FinishReason())
	})
}

func TestMessage_IsThinking(t *testing.T) {
	t.Parallel()

	t.Run("true when reasoning present but no text and not finished", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{Thinking: "hmm"}}}
		require.True(t, m.IsThinking())
	})

	t.Run("false when text is also present", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			ReasoningContent{Thinking: "hmm"},
			TextContent{Text: "answer"},
		}}
		require.False(t, m.IsThinking())
	})

	t.Run("false when finished", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			ReasoningContent{Thinking: "hmm"},
			Finish{Reason: FinishReasonEndTurn},
		}}
		require.False(t, m.IsThinking())
	})

	t.Run("false when no reasoning", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{TextContent{Text: "hi"}}}
		require.False(t, m.IsThinking())
	})
}

func TestMessage_AppendContent(t *testing.T) {
	t.Parallel()

	t.Run("appends to existing text content", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{TextContent{Text: "hel"}}}
		m.AppendContent("lo")
		require.Equal(t, "hello", m.Content().Text)
	})

	t.Run("creates new text content if none exists", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AppendContent("new")
		require.Equal(t, "new", m.Content().Text)
	})
}

func TestMessage_AppendReasoningContent(t *testing.T) {
	t.Parallel()

	t.Run("appends to existing reasoning", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{Thinking: "part1", StartedAt: 100}}}
		m.AppendReasoningContent(" part2")
		rc := m.ReasoningContent()
		require.Equal(t, "part1 part2", rc.Thinking)
		require.Equal(t, int64(100), rc.StartedAt) // Preserved.
	})

	t.Run("creates new reasoning if none exists", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AppendReasoningContent("new reasoning")
		require.Equal(t, "new reasoning", m.ReasoningContent().Thinking)
		require.NotZero(t, m.ReasoningContent().StartedAt)
	})
}

func TestMessage_AppendThoughtSignature(t *testing.T) {
	t.Parallel()

	t.Run("appends to existing reasoning", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{Thinking: "think", Signature: "sig1"}}}
		m.AppendThoughtSignature("ts1", "tool1")
		rc := m.ReasoningContent()
		require.Equal(t, "ts1", rc.ThoughtSignature)
		require.Equal(t, "tool1", rc.ToolID)
		require.Equal(t, "think", rc.Thinking) // Preserved.
	})

	t.Run("creates new part if no reasoning", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AppendThoughtSignature("sig", "")
		require.Equal(t, "sig", m.ReasoningContent().ThoughtSignature)
	})
}

func TestMessage_AppendReasoningSignature(t *testing.T) {
	t.Parallel()

	t.Run("appends to existing signature", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{Thinking: "t", Signature: "s1"}}}
		m.AppendReasoningSignature("s2")
		require.Equal(t, "s1s2", m.ReasoningContent().Signature)
	})

	t.Run("creates new part if no reasoning", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AppendReasoningSignature("sig")
		require.Equal(t, "sig", m.ReasoningContent().Signature)
	})
}

func TestMessage_FinishThinking(t *testing.T) {
	t.Parallel()

	t.Run("sets finished at timestamp", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{
			Thinking:  "done",
			StartedAt: 100,
		}}}
		m.FinishThinking()
		require.NotZero(t, m.ReasoningContent().FinishedAt)
	})

	t.Run("does not overwrite existing finished at", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{
			Thinking:   "done",
			StartedAt:  100,
			FinishedAt: 200,
		}}}
		m.FinishThinking()
		require.Equal(t, int64(200), m.ReasoningContent().FinishedAt)
	})

	t.Run("no-op when no reasoning", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{TextContent{Text: "hi"}}}
		m.FinishThinking() // Should not panic.
		require.Len(t, m.Parts, 1)
	})
}

func TestMessage_ThinkingDuration(t *testing.T) {
	t.Parallel()

	t.Run("zero when no started at", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{Thinking: "hmm"}}}
		require.Equal(t, time.Duration(0), m.ThinkingDuration())
	})

	t.Run("calculates duration with finished at", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ReasoningContent{
			Thinking:   "hmm",
			StartedAt:  1000,
			FinishedAt: 1005,
		}}}
		require.Equal(t, 5*time.Second, m.ThinkingDuration())
	})
}

func TestMessage_FinishToolCall(t *testing.T) {
	t.Parallel()

	t.Run("marks matching tool call as finished", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			ToolCall{ID: "tc1", Name: "bash", Input: "ls", Finished: false},
			ToolCall{ID: "tc2", Name: "edit", Input: "f", Finished: false},
		}}
		m.FinishToolCall("tc1")
		tcs := m.ToolCalls()
		require.True(t, tcs[0].Finished)
		require.False(t, tcs[1].Finished)
	})

	t.Run("no-op for non-existent ID", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ToolCall{ID: "tc1", Finished: false}}}
		m.FinishToolCall("nonexistent")
		require.False(t, m.ToolCalls()[0].Finished)
	})
}

func TestMessage_AppendToolCallInput(t *testing.T) {
	t.Parallel()

	t.Run("appends input to matching tool call", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ToolCall{ID: "tc1", Input: "part1"}}}
		m.AppendToolCallInput("tc1", " part2")
		require.Equal(t, "part1 part2", m.ToolCalls()[0].Input)
	})

	t.Run("no-op for non-existent ID", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ToolCall{ID: "tc1", Input: "orig"}}}
		m.AppendToolCallInput("nonexistent", "extra")
		require.Equal(t, "orig", m.ToolCalls()[0].Input)
	})
}

func TestMessage_AddToolCall(t *testing.T) {
	t.Parallel()

	t.Run("adds new tool call", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AddToolCall(ToolCall{ID: "tc1", Name: "bash"})
		require.Len(t, m.ToolCalls(), 1)
	})

	t.Run("updates existing tool call by ID", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{ToolCall{ID: "tc1", Name: "bash", Input: ""}}}
		m.AddToolCall(ToolCall{ID: "tc1", Name: "bash", Input: "ls"})
		require.Len(t, m.ToolCalls(), 1)
		require.Equal(t, "ls", m.ToolCalls()[0].Input)
	})
}

func TestMessage_SetToolCalls(t *testing.T) {
	t.Parallel()

	t.Run("replaces existing tool calls", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{
			TextContent{Text: "text"},
			ToolCall{ID: "old"},
		}}
		m.SetToolCalls([]ToolCall{
			{ID: "new1"},
			{ID: "new2"},
		})
		tcs := m.ToolCalls()
		require.Len(t, tcs, 2)
		require.Equal(t, "new1", tcs[0].ID)
		require.Equal(t, "new2", tcs[1].ID)
		// Non-tool-call parts preserved.
		require.Equal(t, "text", m.Content().Text)
	})
}

func TestMessage_AddToolResult(t *testing.T) {
	t.Parallel()

	t.Run("appends tool result", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AddToolResult(ToolResult{ToolCallID: "tc1", Content: "out"})
		require.Len(t, m.ToolResults(), 1)
	})
}

func TestMessage_SetToolResults(t *testing.T) {
	t.Parallel()

	t.Run("appends multiple tool results", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.SetToolResults([]ToolResult{
			{ToolCallID: "tc1"},
			{ToolCallID: "tc2"},
		})
		require.Len(t, m.ToolResults(), 2)
	})
}

func TestMessage_Clone(t *testing.T) {
	t.Parallel()

	t.Run("deep copies parts slice", func(t *testing.T) {
		t.Parallel()
		m := &Message{
			ID:    "msg1",
			Role:  Assistant,
			Parts: []ContentPart{TextContent{Text: "original"}},
		}
		clone := m.Clone()

		// Modify original.
		m.Parts[0] = TextContent{Text: "modified"}

		// Clone should be unaffected.
		require.Equal(t, "original", clone.Content().Text)
		require.Equal(t, "msg1", clone.ID)
	})
}

func TestMessage_AddFinish(t *testing.T) {
	t.Parallel()

	t.Run("adds finish part", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AddFinish(FinishReasonEndTurn, "done", "")
		require.True(t, m.IsFinished())
		require.Equal(t, FinishReasonEndTurn, m.FinishReason())
	})

	t.Run("replaces existing finish part", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{Finish{Reason: FinishReasonMaxTokens}}}
		m.AddFinish(FinishReasonEndTurn, "completed", "")
		require.Equal(t, FinishReasonEndTurn, m.FinishReason())
		// Only one finish part.
		count := 0
		for _, p := range m.Parts {
			if _, ok := p.(Finish); ok {
				count++
			}
		}
		require.Equal(t, 1, count)
	})
}

func TestMessage_AddImageURL(t *testing.T) {
	t.Parallel()

	t.Run("adds image URL content", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AddImageURL("http://img.png", "high")
		imgs := m.ImageURLContent()
		require.Len(t, imgs, 1)
		require.Equal(t, "http://img.png", imgs[0].URL)
		require.Equal(t, "high", imgs[0].Detail)
	})
}

func TestMessage_AddBinary(t *testing.T) {
	t.Parallel()

	t.Run("adds binary content", func(t *testing.T) {
		t.Parallel()
		m := &Message{Parts: []ContentPart{}}
		m.AddBinary("image/png", []byte{0x89, 0x50})
		bins := m.BinaryContent()
		require.Len(t, bins, 1)
		require.Equal(t, "image/png", bins[0].MIMEType)
	})
}

func TestBinaryContent_String(t *testing.T) {
	t.Parallel()

	t.Run("OpenAI format includes data URI prefix", func(t *testing.T) {
		t.Parallel()
		bc := BinaryContent{MIMEType: "text/plain", Data: []byte("hello")}
		result := bc.String("openai")
		require.Contains(t, result, "data:text/plain;base64,")
	})

	t.Run("non-OpenAI returns raw base64", func(t *testing.T) {
		t.Parallel()
		bc := BinaryContent{MIMEType: "text/plain", Data: []byte("hello")}
		result := bc.String("anthropic")
		require.NotContains(t, result, "data:")
	})
}
