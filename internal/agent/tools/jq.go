package tools

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/permission"
)

type JqParams struct {
	InputFile  string `json:"input_file,omitempty" jsonschema:"description=Path to a JSON file to query"`
	Expression string `json:"expression,omitempty" jsonschema:"description=jq filter expression (default: .)"`
	RawJSON    string `json:"raw_json,omitempty" jsonschema:"description=Raw JSON string to query (alternative to input_file)"`
	Compact    bool   `json:"compact,omitempty" jsonschema:"description=Output compact JSON instead of pretty-printed"`
}

const JqToolName = "jq"

//go:embed jq.md
var jqDescription []byte

func NewJqTool(
	permissions permission.Service,
	workingDir string,
) fantasy.AgentTool {
	return fantasy.NewParallelAgentTool(
		JqToolName,
		FirstLineDescription(jqDescription),
		func(ctx context.Context, params JqParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			if params.Expression == "" {
				params.Expression = "."
			}

			var input string
			if params.InputFile != "" {
				if !filepath.IsAbs(params.InputFile) {
					params.InputFile = filepath.Join(workingDir, params.InputFile)
				}
				data, err := os.ReadFile(params.InputFile)
				if err != nil {
					return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to read %s: %v", params.InputFile, err)), nil
				}
				input = string(data)
			} else if params.RawJSON != "" {
				input = params.RawJSON
			} else {
				return fantasy.NewTextErrorResponse("Provide either input_file or raw_json parameter."), nil
			}

			jqBin, err := exec.LookPath("jq")
			if err != nil {
				return fallbackJSONQuery(input, params.Expression)
			}

			args := []string{params.Expression}
			if params.Compact {
				args = append([]string{"-c"}, args...)
			}

			cmd := exec.CommandContext(ctx, jqBin, args...)
			cmd.Stdin = strings.NewReader(input)
			out, err := cmd.CombinedOutput()
			if err != nil {
				return fantasy.NewTextResponse(fmt.Sprintf("jq error: %s\n%s", err, string(out))), nil
			}

			metadata, _ := json.Marshal(map[string]any{
				"expression": params.Expression,
				"source":     params.InputFile,
				"compact":    params.Compact,
			})

			return fantasy.WithResponseMetadata(
				fantasy.NewTextResponse(strings.TrimSpace(string(out))),
				metadata,
			), nil
		},
	)
}

func fallbackJSONQuery(input, expression string) (fantasy.ToolResponse, error) {
	var data any
	if err := json.Unmarshal([]byte(input), &data); err != nil {
		return fantasy.NewTextErrorResponse(fmt.Sprintf("Invalid JSON and jq not available: %v", err)), nil
	}

	if expression == "." {
		pretty, _ := json.MarshalIndent(data, "", "  ")
		return fantasy.NewTextResponse(string(pretty)), nil
	}

	return fantasy.NewTextResponse(fmt.Sprintf("jq not installed. Simple pretty-print:\n%s\n\nInstall jq for full expression support.", input)), nil
}
