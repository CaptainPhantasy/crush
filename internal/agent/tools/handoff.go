package tools

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/permission"
)

// HandoffParams holds parameters for the handoff tool.
type HandoffParams struct {
	Include []string `json:"include,omitempty" description:"What to include in the handoff: changed_files, pending_tasks, decisions, blockers (default: all)"`
}

// HandoffDocument represents a structured handoff for session continuity.
type HandoffDocument struct {
	ChangedFiles   []string `json:"changed_files"`
	PendingTasks   []string `json:"pending_tasks"`
	Decisions      []string `json:"decisions"`
	Blockers       []string `json:"blockers"`
	SessionSummary string   `json:"session_summary"`
	CreatedAt      string   `json:"created_at"`
}

const HandoffToolName = "handoff"

//go:embed handoff.md
var handoffDescription []byte

// NewHandoffTool creates a tool that generates session handoff documents.
func NewHandoffTool(
	permissions permission.Service,
	workingDir string,
) fantasy.AgentTool {
	return fantasy.NewAgentTool(
		HandoffToolName,
		FirstLineDescription(handoffDescription),
		func(ctx context.Context, params HandoffParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			sessionID := GetSessionFromContext(ctx)
			if sessionID == "" {
				return fantasy.ToolResponse{}, fmt.Errorf("session ID is required")
			}

			// Default to all sections
			if len(params.Include) == 0 {
				params.Include = []string{"changed_files", "pending_tasks", "decisions", "blockers"}
			}

			// Request permission
			p, err := permissions.Request(ctx,
				permission.CreatePermissionRequest{
					SessionID:   sessionID,
					ToolCallID:  call.ID,
					ToolName:    HandoffToolName,
					Action:      "write",
					Description: "Generate handoff document for session continuity",
				},
			)
			if err != nil {
				return fantasy.ToolResponse{}, err
			}
			if !p {
				return fantasy.ToolResponse{}, permission.ErrorPermissionDenied
			}

			doc := HandoffDocument{
				CreatedAt: time.Now().UTC().Format(time.RFC3339),
			}

			// The model provides the content through context — we generate the structure
			// The actual content comes from what the model knows about the session
			var sb strings.Builder
			sb.WriteString("# Session Handoff\n\n")
			sb.WriteString(fmt.Sprintf("Generated: %s\n", doc.CreatedAt))
			sb.WriteString(fmt.Sprintf("Session ID: %s\n\n", sessionID))

			for _, section := range params.Include {
				switch section {
				case "changed_files":
					sb.WriteString("## Changed Files\n\n")
					sb.WriteString("<!-- List files that were modified in this session -->\n\n")
				case "pending_tasks":
					sb.WriteString("## Pending Tasks\n\n")
					sb.WriteString("<!-- List tasks that remain incomplete -->\n\n")
				case "decisions":
					sb.WriteString("## Decisions Made\n\n")
					sb.WriteString("<!-- List key architectural/implementation decisions -->\n\n")
				case "blockers":
					sb.WriteString("## Blockers\n\n")
					sb.WriteString("<!-- List anything blocking progress -->\n\n")
				}
			}

			sb.WriteString("## Context\n\n")
			sb.WriteString("<!-- Any additional context needed for the next session -->\n")

			// Write to HANDOFF.md in working directory
			handoffPath := filepath.Join(workingDir, "HANDOFF.md")
			if err := os.WriteFile(handoffPath, []byte(sb.String()), 0o644); err != nil {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Failed to write handoff document: %v", err)), nil
			}

			return fantasy.WithResponseMetadata(
				fantasy.NewTextResponse(fmt.Sprintf("Handoff document written to %s. The document structure has been created — fill in the sections with session-specific details.", handoffPath)),
				doc,
			), nil
		},
	)
}
