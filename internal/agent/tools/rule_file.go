package tools

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/permission"
)

type RuleFileParams struct {
	Action  string `json:"action" jsonschema:"description=One of: create, edit, toggle, list"`
	Name    string `json:"name,omitempty" jsonschema:"description=Rule file name (.crushrules, .cursorrules, FLOYD.md). Default: .crushrules"`
	Content string `json:"content,omitempty" jsonschema:"description=Rule content to write (required for create/edit)"`
	Enabled bool   `json:"enabled,omitempty" jsonschema:"description=For toggle: set enabled/disabled state"`
}

const RuleFileToolName = "rule_file"

//go:embed rule_file.md
var ruleFileDescription []byte

var recognizedRuleFiles = []string{".crushrules", ".cursorrules", "FLOYD.md", ".floydrules"}

func NewRuleFileTool(
	permissions permission.Service,
	workingDir string,
) fantasy.AgentTool {
	return fantasy.NewAgentTool(
		RuleFileToolName,
		FirstLineDescription(ruleFileDescription),
		func(ctx context.Context, params RuleFileParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			sessionID := GetSessionFromContext(ctx)
			if sessionID == "" {
				return fantasy.ToolResponse{}, fmt.Errorf("session ID is required")
			}

			action := strings.ToLower(params.Action)
			if params.Name == "" {
				params.Name = ".crushrules"
			}

			actions := map[string]bool{"create": true, "edit": true, "toggle": true, "list": true}
			if !actions[action] {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Invalid action %q. Use: create, edit, toggle, list", params.Action)), nil
			}

			if action != "list" {
				p, err := permissions.Request(ctx,
					permission.CreatePermissionRequest{
						SessionID:   sessionID,
						ToolCallID:  call.ID,
						ToolName:    RuleFileToolName,
						Action:      "write",
						Description: fmt.Sprintf("%s rule file %s", action, params.Name),
					},
				)
				if err != nil {
					return fantasy.ToolResponse{}, err
				}
				if !p {
					return fantasy.ToolResponse{}, permission.ErrorPermissionDenied
				}
			}

			switch action {
			case "create":
				return ruleFileCreate(workingDir, params)
			case "edit":
				return ruleFileEdit(workingDir, params)
			case "toggle":
				return ruleFileToggle(workingDir, params)
			case "list":
				return ruleFileList(workingDir)
			default:
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Unknown action: %s", action)), nil
			}
		},
	)
}

func ruleFilePath(workingDir, name string) string {
	return filepath.Join(workingDir, name)
}

func ruleFileCreate(workingDir string, params RuleFileParams) (fantasy.ToolResponse, error) {
	if params.Content == "" {
		return fantasy.NewTextErrorResponse("content is required for create action."), nil
	}

	path := ruleFilePath(workingDir, params.Name)
	if _, err := os.Stat(path); err == nil {
		return fantasy.NewTextErrorResponse(fmt.Sprintf("Rule file %s already exists. Use edit action to modify it.", params.Name)), nil
	}

	if err := os.WriteFile(path, []byte(params.Content+"\n"), 0o644); err != nil {
		return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to create %s: %v", params.Name, err)), nil
	}

	return fantasy.NewTextResponse(fmt.Sprintf("Created %s (%d bytes)", params.Name, len(params.Content))), nil
}

func ruleFileEdit(workingDir string, params RuleFileParams) (fantasy.ToolResponse, error) {
	if params.Content == "" {
		return fantasy.NewTextErrorResponse("content is required for edit action."), nil
	}

	path := ruleFilePath(workingDir, params.Name)

	var existing string
	if data, err := os.ReadFile(path); err == nil {
		existing = string(data)
	}

	newContent := existing
	if existing != "" && !strings.HasSuffix(existing, "\n") {
		newContent += "\n"
	}
	newContent += params.Content + "\n"

	if err := os.WriteFile(path, []byte(newContent), 0o644); err != nil {
		return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to edit %s: %v", params.Name, err)), nil
	}

	return fantasy.NewTextResponse(fmt.Sprintf("Updated %s (%d bytes total)", params.Name, len(newContent))), nil
}

func ruleFileToggle(workingDir string, params RuleFileParams) (fantasy.ToolResponse, error) {
	path := ruleFilePath(workingDir, params.Name)
	disabledPath := path + ".disabled"

	if _, err := os.Stat(path); err == nil {
		if err := os.Rename(path, disabledPath); err != nil {
			return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to disable %s: %v", params.Name, err)), nil
		}
		return fantasy.NewTextResponse(fmt.Sprintf("Disabled %s (renamed to %s.disabled)", params.Name, params.Name)), nil
	}

	if _, err := os.Stat(disabledPath); err == nil {
		if err := os.Rename(disabledPath, path); err != nil {
			return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to enable %s: %v", params.Name, err)), nil
		}
		return fantasy.NewTextResponse(fmt.Sprintf("Enabled %s", params.Name)), nil
	}

	return fantasy.NewTextErrorResponse(fmt.Sprintf("Rule file %s not found.", params.Name)), nil
}

func ruleFileList(workingDir string) (fantasy.ToolResponse, error) {
	var sb strings.Builder
	sb.WriteString("Rule files:\n\n")

	for _, name := range recognizedRuleFiles {
		path := ruleFilePath(workingDir, name)
		disabledPath := path + ".disabled"

		if _, err := os.Stat(path); err == nil {
			data, _ := os.ReadFile(path)
			lines := strings.Count(string(data), "\n")
			sb.WriteString(fmt.Sprintf("  %s — enabled (%d lines)\n", name, lines))
		} else if _, err := os.Stat(disabledPath); err == nil {
			sb.WriteString(fmt.Sprintf("  %s — disabled\n", name))
		}
	}

	metadata, _ := json.Marshal(map[string]any{
		"action": "list",
	})

	return fantasy.WithResponseMetadata(
		fantasy.NewTextResponse(sb.String()),
		metadata,
	), nil
}
