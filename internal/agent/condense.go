// Package agent provides the core orchestration layer for Crush AI agents.
//
// This file implements proactive context condensation: when estimated token
// usage exceeds a configurable threshold of the context window, older tool
// outputs are compacted and recent ones are truncated to prevent context bloat.
// All compacted outputs include provenance markers explaining what was removed
// and how to recover the full output.
package agent

import (
	"fmt"
	"log/slog"

	"charm.land/fantasy"
)

const (
	defaultContextWindow         = 120_000
	maxContextWindow             = 200_000
	contextUtilizationThreshold  = 0.85
	olderMessageCutoff           = 0.60
	olderCompactTokenThreshold   = 2000
	olderCompactKeepBytes        = 4000
	recentTruncateTokenThreshold = 7500
	recentTruncateKeepBytes      = 30_000
	systemMessageTokenEstimate   = 200
	charsPerToken                = 4
)

// EstimateTokens returns a rough token estimate for a slice of messages.
// Tool results and text parts are estimated at ~4 chars per token; system
// messages carry a fixed overhead.
func EstimateTokens(msgs []fantasy.Message) int {
	total := 0
	for _, msg := range msgs {
		for _, part := range msg.Content {
			if tr, ok := part.(fantasy.ToolResultPart); ok {
				if txt, ok := tr.Output.(fantasy.ToolResultOutputContentText); ok {
					total += len(txt.Text) / charsPerToken
				}
			} else if tp, ok := part.(fantasy.TextPart); ok {
				total += len(tp.Text) / charsPerToken
			}
		}
		if msg.Role == fantasy.MessageRoleSystem {
			total += systemMessageTokenEstimate
		}
	}
	return total
}

// clampContextWindow returns contextWindow clamped to a reasonable range.
// If the input is zero or negative, a default is used; values above the
// maximum are capped.
func clampContextWindow(contextWindow int) int {
	cw := contextWindow
	if cw <= 0 {
		cw = defaultContextWindow
	}
	if cw > maxContextWindow {
		cw = maxContextWindow
	}
	return cw
}

// CondenseToolOutputs proactively compacts tool outputs when estimated
// token usage exceeds the context utilization threshold. Older messages
// (first 60%) are aggressively compacted with provenance markers; more
// recent messages are truncated at a higher threshold.
//
// This function modifies msgs in place. Compacted outputs include a
// marker explaining what was removed and how to recover the full output.
func CondenseToolOutputs(msgs []fantasy.Message, contextWindow int) {
	cw := clampContextWindow(contextWindow)
	totalTokens := EstimateTokens(msgs)
	maxAllowed := int(float64(cw) * contextUtilizationThreshold)

	if totalTokens <= maxAllowed {
		return
	}

	slog.Warn("Context bloat detected, proactively compacting tool outputs.",
		"tokens", totalTokens, "max", maxAllowed)

	olderBound := int(float64(len(msgs)) * olderMessageCutoff)
	compactOlder(msgs, olderBound)
	truncateRecent(msgs, olderBound)
}

// compactOlder aggressively compacts tool outputs in the older portion
// of the message history. Outputs above the token threshold are replaced
// with a truncated version and a provenance marker.
func compactOlder(msgs []fantasy.Message, bound int) {
	for i := range bound {
		if msgs[i].Role != fantasy.MessageRoleTool {
			continue
		}
		for j, part := range msgs[i].Content {
			tr, ok := part.(fantasy.ToolResultPart)
			if !ok {
				continue
			}
			txt, ok := tr.Output.(fantasy.ToolResultOutputContentText)
			if !ok {
				continue
			}
			estTokens := len(txt.Text) / charsPerToken
			if estTokens <= olderCompactTokenThreshold {
				continue
			}
			keepBytes := olderCompactKeepBytes
			if keepBytes > len(txt.Text) {
				keepBytes = len(txt.Text)
			}
			tr.Output = fantasy.ToolResultOutputContentText{
				Text: fmt.Sprintf(
					"[Older tool output compacted: %d bytes → %d bytes. "+
						"Re-run the tool if you need full output.]\n\n%s\n... [COMPACTED]",
					len(txt.Text), keepBytes, txt.Text[:keepBytes],
				),
			}
			msgs[i].Content[j] = tr
		}
	}
}

// truncateRecent truncates large tool outputs in the recent portion of
// the message history. Only outputs above the token threshold are affected.
func truncateRecent(msgs []fantasy.Message, startIdx int) {
	for i := startIdx; i < len(msgs); i++ {
		if msgs[i].Role != fantasy.MessageRoleTool {
			continue
		}
		for j, part := range msgs[i].Content {
			tr, ok := part.(fantasy.ToolResultPart)
			if !ok {
				continue
			}
			txt, ok := tr.Output.(fantasy.ToolResultOutputContentText)
			if !ok {
				continue
			}
			estTokens := len(txt.Text) / charsPerToken
			if estTokens <= recentTruncateTokenThreshold {
				continue
			}
			keepBytes := recentTruncateKeepBytes
			if keepBytes > len(txt.Text) {
				keepBytes = len(txt.Text)
			}
			tr.Output = fantasy.ToolResultOutputContentText{
				Text: txt.Text[:keepBytes] + fmt.Sprintf(
					"\n\n... [TRUNCATED: %d → %d bytes. Re-run the tool if you need full output.]",
					len(txt.Text), keepBytes,
				),
			}
			msgs[i].Content[j] = tr
		}
	}
}
