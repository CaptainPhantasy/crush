package tools

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/diff"
	"github.com/charmbracelet/crush/internal/filepathext"
	"github.com/charmbracelet/crush/internal/filetracker"
	"github.com/charmbracelet/crush/internal/fsext"
	"github.com/charmbracelet/crush/internal/history"
	"github.com/charmbracelet/crush/internal/lsp"
	"github.com/charmbracelet/crush/internal/permission"
	"github.com/charmbracelet/crush/internal/shell"
)

// BatchOperation represents a single operation within a batch.
type BatchOperation struct {
	Type    string `json:"type" description:"Operation type: edit, create, delete, move"`
	Path    string `json:"path" description:"Absolute path to the file"`
	Search  string `json:"search,omitempty" description:"Text to search for (edit type)"`
	Replace string `json:"replace,omitempty" description:"Text to replace with (edit type)"`
	Content string `json:"content,omitempty" description:"File content (create type)"`
	From    string `json:"from,omitempty" description:"Source path (move type)"`
	To      string `json:"to,omitempty" description:"Destination path (move type)"`
}

// BatchParams holds all parameters for the batch tool.
type BatchParams struct {
	Operations []BatchOperation `json:"operations" description:"Array of operations to perform sequentially"`
	Verify     string           `json:"verify,omitempty" description:"Shell command to run after all operations (e.g. 'npm run typecheck && npm test')"`
	DryRun     bool             `json:"dry_run,omitempty" description:"Preview changes without applying them (default false)"`
}

// BatchPermissionsParams holds parameters shown in permission prompts.
type BatchPermissionsParams struct {
	OperationCount int      `json:"operation_count"`
	Paths          []string `json:"paths"`
}

// BatchResult holds the result of a batch operation.
type BatchResult struct {
	Applied      int      `json:"applied"`
	Failed       int      `json:"failed"`
	RolledBack   int      `json:"rolled_back"`
	Diff         string   `json:"diff"`
	VerifyOutput string   `json:"verify_output,omitempty"`
	FilesChanged []string `json:"files_changed"`
}

const BatchToolName = "batch"

//go:embed batch.md
var batchDescription []byte

// NewBatchTool creates a batch tool that applies multiple operations atomically.
func NewBatchTool(
	lspManager *lsp.Manager,
	permissions permission.Service,
	files history.Service,
	filetracker filetracker.Service,
	workingDir string,
) fantasy.AgentTool {
	return fantasy.NewAgentTool(
		BatchToolName,
		FirstLineDescription(batchDescription),
		func(ctx context.Context, params BatchParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			if len(params.Operations) == 0 {
				return fantasy.NewTextErrorResponse("at least one operation is required"), nil
			}

			sessionID := GetSessionFromContext(ctx)
			if sessionID == "" {
				return fantasy.ToolResponse{}, fmt.Errorf("session ID is required for batch operations")
			}

			// Resolve all paths
			paths := make([]string, 0, len(params.Operations))
			for i := range params.Operations {
				if params.Operations[i].Path != "" {
					params.Operations[i].Path = filepathext.SmartJoin(workingDir, params.Operations[i].Path)
					paths = append(paths, params.Operations[i].Path)
				}
				if params.Operations[i].From != "" {
					params.Operations[i].From = filepathext.SmartJoin(workingDir, params.Operations[i].From)
				}
				if params.Operations[i].To != "" {
					params.Operations[i].To = filepathext.SmartJoin(workingDir, params.Operations[i].To)
				}
			}

			// Request permission
			p, err := permissions.Request(ctx,
				permission.CreatePermissionRequest{
					SessionID:   sessionID,
					ToolCallID:  call.ID,
					ToolName:    BatchToolName,
					Action:      "write",
					Description: fmt.Sprintf("Batch operation: %d file operations", len(params.Operations)),
					Params: BatchPermissionsParams{
						OperationCount: len(params.Operations),
						Paths:          paths,
					},
				},
			)
			if err != nil {
				return fantasy.ToolResponse{}, err
			}
			if !p {
				return fantasy.ToolResponse{}, permission.ErrorPermissionDenied
			}

			result := BatchResult{
				FilesChanged: make([]string, 0),
			}

			// Track file states for rollback
			originalStates := make(map[string]string)

			for i, op := range params.Operations {
				// Save original state for potential rollback
				if content, err := os.ReadFile(op.Path); err == nil {
					originalStates[op.Path] = string(content)
				}

				if params.DryRun {
					result.Applied++
					result.FilesChanged = append(result.FilesChanged, op.Path)
					continue
				}

				switch strings.ToLower(op.Type) {
				case "edit":
					if err := applyBatchEdit(op); err != nil {
						result.Failed++
						// Rollback all previous operations
						rollbackStates(originalStates)
						result.RolledBack = len(originalStates)
						return fantasy.WithResponseMetadata(
							fantasy.NewTextErrorResponse(fmt.Sprintf("Operation %d failed: %v. All previous operations rolled back.", i, err)),
							result,
						), nil
					}
					result.Applied++
					result.FilesChanged = append(result.FilesChanged, op.Path)
					filetracker.RecordRead(ctx, sessionID, op.Path)

				case "create":
					if err := applyBatchCreate(op); err != nil {
						result.Failed++
						rollbackStates(originalStates)
						result.RolledBack = len(originalStates)
						return fantasy.WithResponseMetadata(
							fantasy.NewTextErrorResponse(fmt.Sprintf("Create operation %d failed: %v. All previous operations rolled back.", i, err)),
							result,
						), nil
					}
					result.Applied++
					result.FilesChanged = append(result.FilesChanged, op.Path)
					filetracker.RecordRead(ctx, sessionID, op.Path)

				case "delete":
					if err := os.Remove(op.Path); err != nil && !os.IsNotExist(err) {
						result.Failed++
						rollbackStates(originalStates)
						result.RolledBack = len(originalStates)
						return fantasy.WithResponseMetadata(
							fantasy.NewTextErrorResponse(fmt.Sprintf("Delete operation %d failed: %v. All previous operations rolled back.", i, err)),
							result,
						), nil
					}
					result.Applied++
					result.FilesChanged = append(result.FilesChanged, op.Path)

				case "move":
					if err := os.Rename(op.From, op.To); err != nil {
						result.Failed++
						rollbackStates(originalStates)
						result.RolledBack = len(originalStates)
						return fantasy.WithResponseMetadata(
							fantasy.NewTextErrorResponse(fmt.Sprintf("Move operation %d failed: %v. All previous operations rolled back.", i, err)),
							result,
						), nil
					}
					result.Applied++
					result.FilesChanged = append(result.FilesChanged, op.From)

				default:
					return fantasy.NewTextErrorResponse(fmt.Sprintf("Unknown operation type: %s (must be edit, create, delete, or move)", op.Type)), nil
				}
			}

			// Generate unified diff of all changes
			var allDiffs strings.Builder
			for path, original := range originalStates {
				if current, err := os.ReadFile(path); err == nil {
					unified, _, _ := diff.GenerateDiff(original, string(current), strings.TrimPrefix(path, workingDir))
					allDiffs.WriteString(unified)
					allDiffs.WriteString("\n")
				}
			}
			result.Diff = allDiffs.String()

			// Run verification command if provided
			if params.Verify != "" && !params.DryRun {
				sh := shell.NewShell(&shell.Options{WorkingDir: workingDir})
				stdout, stderr, err := sh.Exec(ctx, params.Verify)
				if err != nil {
					// Verification failed — rollback everything
					rollbackStates(originalStates)
					result.RolledBack = result.Applied
					result.VerifyOutput = fmt.Sprintf("STDOUT: %s\nSTDERR: %s\nERROR: %v", stdout, stderr, err)
					return fantasy.WithResponseMetadata(
						fantasy.NewTextErrorResponse(fmt.Sprintf("Verification command failed. All %d operations rolled back.\n%s", result.RolledBack, result.VerifyOutput)),
						result,
					), nil
				}
				result.VerifyOutput = stdout
			}

			// Notify LSPs for all changed files
			for _, path := range result.FilesChanged {
				notifyLSPs(ctx, lspManager, path)
			}

			if params.DryRun {
				return fantasy.WithResponseMetadata(
					fantasy.NewTextResponse(fmt.Sprintf("Dry run: %d operations would be applied.\n%s", result.Applied, result.Diff)),
					result,
				), nil
			}

			msg := fmt.Sprintf("Batch complete: %d applied, %d failed.", result.Applied, result.Failed)
			if result.VerifyOutput != "" {
				msg += fmt.Sprintf("\nVerification passed.")
			}
			if result.Diff != "" {
				msg += fmt.Sprintf("\n\n%s", result.Diff)
			}

			return fantasy.WithResponseMetadata(
				fantasy.NewTextResponse(msg),
				result,
			), nil
		},
	)
}

func applyBatchEdit(op BatchOperation) error {
	content, err := os.ReadFile(op.Path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	oldContent, isCrlf := fsext.ToUnixLineEndings(string(content))
	newContent := strings.ReplaceAll(oldContent, op.Search, op.Replace)

	if oldContent == newContent {
		return fmt.Errorf("search text not found in %s", op.Path)
	}

	if isCrlf {
		newContent, _ = fsext.ToWindowsLineEndings(newContent)
	}

	return os.WriteFile(op.Path, []byte(newContent), 0o644)
}

func applyBatchCreate(op BatchOperation) error {
	dir := filepath.Dir(op.Path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating parent directories: %w", err)
	}

	if _, err := os.Stat(op.Path); err == nil {
		return fmt.Errorf("file already exists: %s", op.Path)
	}

	return os.WriteFile(op.Path, []byte(op.Content), 0o644)
}

func rollbackStates(states map[string]string) {
	for path, content := range states {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			// Best-effort rollback — log but don't fail
			fmt.Fprintf(os.Stderr, "rollback failed for %s: %v\n", path, err)
		}
	}
}
