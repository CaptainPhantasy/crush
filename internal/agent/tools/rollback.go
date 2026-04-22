package tools

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"strings"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/filetracker"
	"github.com/charmbracelet/crush/internal/permission"
	"github.com/charmbracelet/crush/internal/wal"
)

// RollbackParams holds parameters for the rollback tool.
type RollbackParams struct {
	To int `json:"to" description:"Roll back to this WAL sequence number. All edits after this number are reversed."`
}

// RollbackResult holds the result of a rollback operation.
type RollbackResult struct {
	RolledBack     int      `json:"rolled_back"`
	FilesAffected  []string `json:"files_affected"`
	TargetSequence int      `json:"target_sequence"`
}

const RollbackToolName = "rollback"

//go:embed rollback.md
var rollbackDescription []byte

// NewRollbackTool creates a tool that rolls back edits using the WAL.
func NewRollbackTool(
	permissions permission.Service,
	filetracker filetracker.Service,
	dataDir string,
) fantasy.AgentTool {
	return fantasy.NewAgentTool(
		RollbackToolName,
		FirstLineDescription(rollbackDescription),
		func(ctx context.Context, params RollbackParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			if params.To < 0 {
				return fantasy.NewTextErrorResponse("'to' must be a non-negative sequence number"), nil
			}

			sessionID := GetSessionFromContext(ctx)
			if sessionID == "" {
				return fantasy.ToolResponse{}, fmt.Errorf("session ID is required")
			}

			// Request permission
			p, err := permissions.Request(ctx,
				permission.CreatePermissionRequest{
					SessionID:   sessionID,
					ToolCallID:  call.ID,
					ToolName:    RollbackToolName,
					Action:      "write",
					Description: fmt.Sprintf("Rollback edits to sequence %d", params.To),
					Params:      params,
				},
			)
			if err != nil {
				return fantasy.ToolResponse{}, err
			}
			if !p {
				return fantasy.ToolResponse{}, permission.ErrorPermissionDenied
			}

			// Open WAL for this session
			w, err := wal.NewWAL(dataDir, sessionID)
			if err != nil {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to open WAL: %v", err)), nil
			}
			defer w.Close()

			// Get entries since target
			entries, err := w.EntriesSince(params.To + 1)
			if err != nil {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to read WAL: %v", err)), nil
			}

			if len(entries) == 0 {
				return fantasy.NewTextResponse(fmt.Sprintf("No edits found after sequence %d. Already at target.", params.To)), nil
			}

			// Apply inverse diffs in reverse order
			filesAffected := make(map[string]bool)
			rolledBack := 0

			for i := len(entries) - 1; i >= 0; i-- {
				entry := entries[i]
				if entry.Diff == "" || entry.Path == "" {
					continue
				}

				// Apply inverse diff
				if err := applyInverseDiff(entry.Path, entry.Diff); err != nil {
					// Log but continue with other entries
					fmt.Fprintf(os.Stderr, "rollback: failed to reverse %s: %v\n", entry.Path, err)
					continue
				}

				rolledBack++
				filesAffected[entry.Path] = true
				filetracker.RecordRead(ctx, sessionID, entry.Path)
			}

			affectedList := make([]string, 0, len(filesAffected))
			for f := range filesAffected {
				affectedList = append(affectedList, f)
			}

			result := RollbackResult{
				RolledBack:     rolledBack,
				FilesAffected:  affectedList,
				TargetSequence: params.To,
			}

			return fantasy.WithResponseMetadata(
				fantasy.NewTextResponse(fmt.Sprintf("Rolled back %d edits to sequence %d. Files affected: %s",
					rolledBack, params.To, strings.Join(affectedList, ", "))),
				result,
			), nil
		},
	)
}

// applyInverseDiff applies a unified diff in reverse to restore the original content.
func applyInverseDiff(path, unifiedDiff string) error {
	// Read current content
	current, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	// Parse the diff and reverse it
	lines := strings.Split(string(current), "\n")
	diffLines := strings.Split(unifiedDiff, "\n")

	lineOffset := 0
	for _, dl := range diffLines {
		if strings.HasPrefix(dl, "@@") {
			// Parse hunk header to get line offset
			// Format: @@ -X,Y +A,B @@
			parts := strings.Split(dl, " ")
			if len(parts) >= 3 {
				var startLine int
				fmt.Sscanf(parts[1], "-%d", &startLine)
				lineOffset = startLine - 1
			}
			continue
		}

		if strings.HasPrefix(dl, "+") {
			// This was an addition — remove it (inverse is removal)
			if lineOffset < len(lines) {
				content := strings.TrimPrefix(dl, "+")
				if lineOffset < len(lines) && lines[lineOffset] == content {
					lines = append(lines[:lineOffset], lines[lineOffset+1:]...)
				}
			}
		} else if strings.HasPrefix(dl, "-") {
			// This was a removal — add it back (inverse is addition)
			content := strings.TrimPrefix(dl, "-")
			if lineOffset <= len(lines) {
				lines = append(lines[:lineOffset], append([]string{content}, lines[lineOffset:]...)...)
				lineOffset++
			}
		} else if !strings.HasPrefix(dl, "\\ ") {
			lineOffset++
		}
	}

	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}
