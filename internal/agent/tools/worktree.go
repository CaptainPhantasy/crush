package tools

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/permission"
)

type WorktreeParams struct {
	Action string `json:"action" jsonschema:"description=One of: create, list, remove, merge"`
	Branch string `json:"branch,omitempty" jsonschema:"description=Branch name (required for create/remove)"`
	Path   string `json:"path,omitempty" jsonschema:"description=Target directory path for create (default: auto from branch)"`
	Force  bool   `json:"force,omitempty" jsonschema:"description=Force removal even with uncommitted changes"`
}

const WorktreeToolName = "worktree"

//go:embed worktree.md
var worktreeDescription []byte

func NewWorktreeTool(
	permissions permission.Service,
	workingDir string,
) fantasy.AgentTool {
	return fantasy.NewAgentTool(
		WorktreeToolName,
		FirstLineDescription(worktreeDescription),
		func(ctx context.Context, params WorktreeParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			sessionID := GetSessionFromContext(ctx)
			if sessionID == "" {
				return fantasy.ToolResponse{}, fmt.Errorf("session ID is required")
			}

			action := strings.ToLower(params.Action)
			actions := map[string]bool{"create": true, "list": true, "remove": true, "merge": true}
			if !actions[action] {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Invalid action %q. Use: create, list, remove, merge", params.Action)), nil
			}

			if action != "list" {
				p, err := permissions.Request(ctx,
					permission.CreatePermissionRequest{
						SessionID:   sessionID,
						ToolCallID:  call.ID,
						ToolName:    WorktreeToolName,
						Action:      "write",
						Description: fmt.Sprintf("git worktree %s", action),
					},
				)
				if err != nil {
					return fantasy.ToolResponse{}, err
				}
				if !p {
					return fantasy.ToolResponse{}, permission.ErrorPermissionDenied
				}
			}

			gitBin, err := exec.LookPath("git")
			if err != nil {
				return fantasy.NewTextErrorResponse("git binary not found in $PATH."), nil
			}

			switch action {
			case "create":
				return worktreeCreate(ctx, gitBin, workingDir, params)
			case "list":
				return worktreeList(ctx, gitBin, workingDir)
			case "remove":
				return worktreeRemove(ctx, gitBin, workingDir, params)
			case "merge":
				return worktreeMerge(ctx, gitBin, workingDir, params)
			default:
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Unknown action: %s", action)), nil
			}
		},
	)
}

func worktreeCreate(ctx context.Context, gitBin, workingDir string, params WorktreeParams) (fantasy.ToolResponse, error) {
	if params.Branch == "" {
		return fantasy.NewTextErrorResponse("branch is required for create action."), nil
	}

	targetPath := params.Path
	if targetPath == "" {
		targetPath = filepath.Join(filepath.Dir(workingDir), strings.ReplaceAll(params.Branch, "/", "-"))
	}
	if !filepath.IsAbs(targetPath) {
		targetPath = filepath.Join(filepath.Dir(workingDir), targetPath)
	}

	cmd := exec.CommandContext(ctx, gitBin, "worktree", "add", "-b", params.Branch, targetPath, "HEAD")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		fallbackCmd := exec.CommandContext(ctx, gitBin, "worktree", "add", targetPath, params.Branch)
		fallbackCmd.Dir = workingDir
		out, err = fallbackCmd.CombinedOutput()
		if err != nil {
			return fantasy.NewTextResponse(fmt.Sprintf("Failed to create worktree: %s\n%s", err, string(out))), nil
		}
	}

	return fantasy.NewTextResponse(fmt.Sprintf("Worktree created:\n%s\nBranch: %s\nPath: %s", strings.TrimSpace(string(out)), params.Branch, targetPath)), nil
}

func worktreeList(ctx context.Context, gitBin, workingDir string) (fantasy.ToolResponse, error) {
	cmd := exec.CommandContext(ctx, gitBin, "worktree", "list", "--porcelain")
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fantasy.NewTextResponse(fmt.Sprintf("Failed to list worktrees: %s", err)), nil
	}

	return fantasy.NewTextResponse(fmt.Sprintf("Worktrees:\n%s", string(out))), nil
}

func worktreeRemove(ctx context.Context, gitBin, workingDir string, params WorktreeParams) (fantasy.ToolResponse, error) {
	if params.Branch == "" {
		return fantasy.NewTextErrorResponse("branch is required for remove action."), nil
	}

	listCmd := exec.CommandContext(ctx, gitBin, "worktree", "list", "--porcelain")
	listCmd.Dir = workingDir
	listOut, _ := listCmd.CombinedOutput()

	var worktreePath string
	for _, line := range strings.Split(string(listOut), "\n") {
		if strings.HasPrefix(line, "worktree ") {
			p := strings.TrimPrefix(line, "worktree ")
			if strings.Contains(filepath.Base(p), strings.ReplaceAll(params.Branch, "/", "-")) {
				worktreePath = p
				break
			}
		}
	}
	if worktreePath == "" {
		return fantasy.NewTextErrorResponse(fmt.Sprintf("Worktree for branch %q not found.", params.Branch)), nil
	}

	args := []string{"worktree", "remove"}
	if params.Force {
		args = append(args, "--force")
	}
	args = append(args, worktreePath)

	cmd := exec.CommandContext(ctx, gitBin, args...)
	cmd.Dir = workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fantasy.NewTextResponse(fmt.Sprintf("Failed to remove worktree: %s\n%s", err, string(out))), nil
	}

	return fantasy.NewTextResponse(fmt.Sprintf("Worktree removed:\n%s", strings.TrimSpace(string(out)))), nil
}

func worktreeMerge(ctx context.Context, gitBin, workingDir string, params WorktreeParams) (fantasy.ToolResponse, error) {
	if params.Branch == "" {
		return fantasy.NewTextErrorResponse("branch is required for merge action."), nil
	}

	mergeCmd := exec.CommandContext(ctx, gitBin, "merge", params.Branch)
	mergeCmd.Dir = workingDir
	mergeOut, err := mergeCmd.CombinedOutput()
	if err != nil {
		return fantasy.NewTextResponse(fmt.Sprintf("Merge failed: %s\n%s\nResolve conflicts manually.", err, string(mergeOut))), nil
	}

	removeCmd := exec.CommandContext(ctx, gitBin, "worktree", "remove", filepath.Join(filepath.Dir(workingDir), strings.ReplaceAll(params.Branch, "/", "-")))
	removeCmd.Dir = workingDir
	removeOut, _ := removeCmd.CombinedOutput()

	metadata, _ := json.Marshal(map[string]any{
		"action": "merge",
		"branch": params.Branch,
	})

	return fantasy.WithResponseMetadata(
		fantasy.NewTextResponse(fmt.Sprintf("Merged %s and cleaned up worktree.\n%s\n%s", params.Branch, strings.TrimSpace(string(mergeOut)), strings.TrimSpace(string(removeOut)))),
		metadata,
	), nil
}
