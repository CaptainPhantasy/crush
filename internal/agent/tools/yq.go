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

type YqParams struct {
	InputFile    string `json:"input_file,omitempty" jsonschema:"description=Path to YAML/TOML/XML/JSON file"`
	Expression   string `json:"expression,omitempty" jsonschema:"description=yq filter expression (default: .)"`
	OutputFormat string `json:"output_format,omitempty" jsonschema:"description=Output format override: yaml, json, toml, xml"`
}

const YqToolName = "yq"

//go:embed yq.md
var yqDescription []byte

var extToFormat = map[string]string{
	".yaml": "yaml", ".yml": "yaml",
	".toml": "toml",
	".xml":  "xml",
	".json": "json",
}

func NewYqTool(
	permissions permission.Service,
	workingDir string,
) fantasy.AgentTool {
	return fantasy.NewParallelAgentTool(
		YqToolName,
		FirstLineDescription(yqDescription),
		func(ctx context.Context, params YqParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			if params.InputFile == "" {
				return fantasy.NewTextErrorResponse("input_file parameter is required."), nil
			}

			if !filepath.IsAbs(params.InputFile) {
				params.InputFile = filepath.Join(workingDir, params.InputFile)
			}

			if _, err := os.Stat(params.InputFile); err != nil {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("File not found: %s", params.InputFile)), nil
			}

			if params.Expression == "" {
				params.Expression = "."
			}

			if params.OutputFormat == "" {
				ext := strings.ToLower(filepath.Ext(params.InputFile))
				if f, ok := extToFormat[ext]; ok {
					params.OutputFormat = f
				} else {
					params.OutputFormat = "yaml"
				}
			}

			yqBin, err := exec.LookPath("yq")
			if err != nil {
				return fallbackFileRead(params.InputFile, params.OutputFormat)
			}

			inputFormat := params.OutputFormat
			if inputFormat == "yaml" {
				inputFormat = "yaml"
			}

			args := []string{}
			if inputFormat != "yaml" {
				args = append(args, "-p", inputFormat)
			}
			if params.OutputFormat != "" && params.OutputFormat != inputFormat {
				args = append(args, "-o", params.OutputFormat)
			}
			args = append(args, params.Expression, params.InputFile)

			cmd := exec.CommandContext(ctx, yqBin, args...)
			cmd.Dir = workingDir
			out, err := cmd.CombinedOutput()
			if err != nil {
				return fantasy.NewTextResponse(fmt.Sprintf("yq error: %s\n%s", err, string(out))), nil
			}

			metadata, _ := json.Marshal(map[string]any{
				"expression":    params.Expression,
				"source":        params.InputFile,
				"output_format": params.OutputFormat,
			})

			return fantasy.WithResponseMetadata(
				fantasy.NewTextResponse(strings.TrimSpace(string(out))),
				metadata,
			), nil
		},
	)
}

func fallbackFileRead(path, format string) (fantasy.ToolResponse, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to read %s: %v", path, err)), nil
	}
	return fantasy.NewTextResponse(fmt.Sprintf("yq not installed. Raw %s content:\n%s", format, string(data))), nil
}
