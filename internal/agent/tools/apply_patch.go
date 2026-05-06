package tools

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/permission"
)

type ApplyPatchParams struct {
	Patch  string `json:"patch" jsonschema:"description=The unified diff content to apply (standard a/b format)"`
	DryRun bool   `json:"dry_run,omitempty" jsonschema:"description=Preview changes without applying them"`
}

const ApplyPatchToolName = "apply_patch"

//go:embed apply_patch.md
var applyPatchDescription []byte

func NewApplyPatchTool(
	permissions permission.Service,
	workingDir string,
) fantasy.AgentTool {
	return fantasy.NewAgentTool(
		ApplyPatchToolName,
		FirstLineDescription(applyPatchDescription),
		func(ctx context.Context, params ApplyPatchParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			sessionID := GetSessionFromContext(ctx)
			if sessionID == "" {
				return fantasy.ToolResponse{}, fmt.Errorf("session ID is required")
			}

			p, err := permissions.Request(ctx,
				permission.CreatePermissionRequest{
					SessionID:   sessionID,
					ToolCallID:  call.ID,
					ToolName:    ApplyPatchToolName,
					Action:      "write",
					Description: "Apply unified diff patch to working directory",
				},
			)
			if err != nil {
				return fantasy.ToolResponse{}, err
			}
			if !p {
				return fantasy.ToolResponse{}, permission.ErrorPermissionDenied
			}

			patchBin, err := exec.LookPath("patch")
			if err != nil {
				return fantasy.NewTextErrorResponse("patch binary not found in $PATH. Install GNU patch or use edit/multiedit instead."), nil
			}

			patchDir := filepath.Join(workingDir, ".floyd")
			os.MkdirAll(patchDir, 0o755)

			patchFile := filepath.Join(patchDir, "temp.patch")
			if err := os.WriteFile(patchFile, []byte(params.Patch), 0o644); err != nil {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to write patch file: %v", err)), nil
			}
			defer os.Remove(patchFile)

			args := []string{"-p1", "-i", patchFile}
			if params.DryRun {
				args = append([]string{"--dry-run"}, args...)
			}

			cmd := exec.CommandContext(ctx, patchBin, args...)
			cmd.Dir = workingDir
			out, err := cmd.CombinedOutput()
			if err != nil {
				return fantasy.NewTextResponse(fmt.Sprintf("Patch failed: %s\nOutput:\n%s", err, string(out))), nil
			}

			prefix := "Patch applied successfully"
			if params.DryRun {
				prefix = "Dry run succeeded (no changes applied)"
			}
			return fantasy.NewTextResponse(fmt.Sprintf("%s:\n%s", prefix, strings.TrimSpace(string(out)))), nil
		},
	)
}
