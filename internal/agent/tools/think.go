package tools

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"charm.land/fantasy"
)

type ThinkParams struct {
	Thought string `json:"thought" jsonschema:"description=The reasoning content: analysis, hypothesis, plan, or tradeoff evaluation"`
}

const ThinkToolName = "think"

//go:embed think.md
var thinkDescription []byte

func NewThinkTool() fantasy.AgentTool {
	return fantasy.NewParallelAgentTool(
		ThinkToolName,
		FirstLineDescription(thinkDescription),
		func(ctx context.Context, params ThinkParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			metadata, _ := json.Marshal(map[string]any{
				"thought_length": len(params.Thought),
				"tool_type":      "reasoning",
			})

			return fantasy.WithResponseMetadata(
				fantasy.NewTextResponse(fmt.Sprintf("Thought recorded (%d chars). Continue with your analysis or proceed to action.", len(params.Thought))),
				metadata,
			), nil
		},
	)
}
