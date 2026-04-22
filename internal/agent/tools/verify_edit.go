package tools

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"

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

// VerifyEditParams holds parameters for the verify-edit tool.
type VerifyEditParams struct {
	FilePath  string       `json:"file_path" description:"The absolute path to the file to modify"`
	OldString string       `json:"old_string" description:"The text to replace"`
	NewString string       `json:"new_string" description:"The text to replace it with"`
	Check     CheckConfig  `json:"check" description:"Verification configuration"`
}

// CheckConfig specifies which verification steps to run after the edit.
type CheckConfig struct {
	Typecheck   bool   `json:"typecheck" description:"Run typecheck command"`
	TestPattern string `json:"test_pattern,omitempty" description:"Test command or pattern to run (e.g. 'go test ./...' or 'npm test')"`
	Lint        bool   `json:"lint,omitempty" description:"Run lint command"`
	BuildCmd    string `json:"build_cmd,omitempty" description:"Build command to run (e.g. 'go build ./...' or 'npm run build')"`
}

// VerifyEditResult holds the full verification result.
type VerifyEditResult struct {
	EditApplied    bool   `json:"edit_applied"`
	TypecheckPass  *bool  `json:"typecheck_pass,omitempty"`
	TestPass       *bool  `json:"test_pass,omitempty"`
	LintPass       *bool  `json:"lint_pass,omitempty"`
	BuildPass      *bool  `json:"build_pass,omitempty"`
	Additions      int    `json:"additions"`
	Removals       int    `json:"removals"`
	ErrorOutput    string `json:"error_output,omitempty"`
	DiffOutput     string `json:"diff,omitempty"`
}

const VerifyEditToolName = "verify_edit"

//go:embed verify_edit.md
var verifyEditDescription []byte

// NewVerifyEditTool creates a tool that applies an edit and verifies it in one call.
func NewVerifyEditTool(
	lspManager *lsp.Manager,
	permissions permission.Service,
	files history.Service,
	filetracker filetracker.Service,
	workingDir string,
) fantasy.AgentTool {
	return fantasy.NewAgentTool(
		VerifyEditToolName,
		FirstLineDescription(verifyEditDescription),
		func(ctx context.Context, params VerifyEditParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			if params.FilePath == "" {
				return fantasy.NewTextErrorResponse("file_path is required"), nil
			}
			if params.OldString == "" || params.NewString == "" {
				return fantasy.NewTextErrorResponse("old_string and new_string are required"), nil
			}

			params.FilePath = filepathext.SmartJoin(workingDir, params.FilePath)
			sessionID := GetSessionFromContext(ctx)
			if sessionID == "" {
				return fantasy.ToolResponse{}, fmt.Errorf("session ID is required")
			}

			// Read before edit gate
			lastRead := filetracker.LastReadTime(ctx, sessionID, params.FilePath)
			if lastRead.IsZero() {
				return fantasy.NewTextErrorResponse("you must read the file before editing it. Use the View tool first"), nil
			}

			// Read current content
			content, err := os.ReadFile(params.FilePath)
			if err != nil {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("failed to read file: %v", err)), nil
			}

			oldContent, isCrlf := fsext.ToUnixLineEndings(string(content))

			// Apply edit
			index := strings.Index(oldContent, params.OldString)
			if index == -1 {
				return fantasy.NewTextErrorResponse("old_string not found in file. Make sure it matches exactly, including whitespace and line breaks."), nil
			}

			lastIndex := strings.LastIndex(oldContent, params.OldString)
			if index != lastIndex {
				return fantasy.NewTextErrorResponse("old_string appears multiple times in the file. Please provide more context to ensure a unique match."), nil
			}

			newContent := oldContent[:index] + params.NewString + oldContent[index+len(params.OldString):]

			if oldContent == newContent {
				return fantasy.NewTextErrorResponse("new content is the same as old content. No changes made."), nil
			}

			// Request permission
			p, err := permissions.Request(ctx,
				permission.CreatePermissionRequest{
					SessionID:   sessionID,
					Path:        params.FilePath,
					ToolCallID:  call.ID,
					ToolName:    VerifyEditToolName,
					Action:      "write",
					Description: fmt.Sprintf("Verify-edit: replace content in %s + run checks", params.FilePath),
					Params: EditPermissionsParams{
						FilePath:   params.FilePath,
						OldContent: oldContent,
						NewContent: newContent,
					},
				},
			)
			if err != nil {
				return fantasy.ToolResponse{}, err
			}
			if !p {
				return fantasy.ToolResponse{}, permission.ErrorPermissionDenied
			}

			// Write the edit
			writeContent := newContent
			if isCrlf {
				writeContent, _ = fsext.ToWindowsLineEndings(newContent)
			}
			if err := os.WriteFile(params.FilePath, []byte(writeContent), 0o644); err != nil {
				return fantasy.ToolResponse{}, fmt.Errorf("failed to write file: %w", err)
			}

			// Update file history
			file, err := files.GetByPathAndSession(ctx, params.FilePath, sessionID)
			if err != nil {
				_, _ = files.Create(ctx, sessionID, params.FilePath, oldContent)
			}
			if file.Content != oldContent {
				_, _ = files.CreateVersion(ctx, sessionID, params.FilePath, oldContent)
			}
			_, _ = files.CreateVersion(ctx, sessionID, params.FilePath, newContent)
			filetracker.RecordRead(ctx, sessionID, params.FilePath)

			result := VerifyEditResult{
				EditApplied: true,
			}

			unified, additions, removals := diff.GenerateDiff(oldContent, newContent, strings.TrimPrefix(params.FilePath, workingDir))
			result.DiffOutput = unified
			result.Additions = additions
			result.Removals = removals

			// Notify LSPs
			notifyLSPs(ctx, lspManager, params.FilePath)

			// Run verification steps
			sh := shell.NewShell(&shell.Options{WorkingDir: workingDir})
			var allErrors []string
			allPass := true

			if params.Check.BuildCmd != "" {
				pass, output := runCheck(ctx, sh, params.Check.BuildCmd)
				result.BuildPass = &pass
				if !pass {
					allPass = false
					allErrors = append(allErrors, fmt.Sprintf("BUILD FAILED:\n%s", output))
				}
			}

			if params.Check.Typecheck {
				cmd := detectTypecheckCommand(workingDir)
				if cmd != "" {
					pass, output := runCheck(ctx, sh, cmd)
					result.TypecheckPass = &pass
					if !pass {
						allPass = false
						allErrors = append(allErrors, fmt.Sprintf("TYPECHECK FAILED:\n%s", output))
					}
				}
			}

			if params.Check.TestPattern != "" {
				pass, output := runCheck(ctx, sh, params.Check.TestPattern)
				result.TestPass = &pass
				if !pass {
					allPass = false
					allErrors = append(allErrors, fmt.Sprintf("TESTS FAILED:\n%s", output))
				}
			}

			if params.Check.Lint {
				cmd := detectLintCommand(workingDir)
				if cmd != "" {
					pass, output := runCheck(ctx, sh, cmd)
					result.LintPass = &pass
					if !pass {
						allPass = false
						allErrors = append(allErrors, fmt.Sprintf("LINT FAILED:\n%s", output))
					}
				}
			}

			if len(allErrors) > 0 {
				result.ErrorOutput = strings.Join(allErrors, "\n\n")
			}

			// Build response
			var msg strings.Builder
			msg.WriteString(fmt.Sprintf("Edit applied to %s (+%d/-%d)\n", params.FilePath, additions, removals))

			if allPass {
				msg.WriteString("All verification checks PASSED.\n")
			} else {
				msg.WriteString("Verification FAILED:\n")
				msg.WriteString(result.ErrorOutput)
				msg.WriteString("\n")
			}

			msg.WriteString(fmt.Sprintf("\n%s", unified))

			return fantasy.WithResponseMetadata(
				fantasy.NewTextResponse(msg.String()),
				result,
			), nil
		},
	)
}

func runCheck(ctx context.Context, sh *shell.Shell, cmd string) (bool, string) {
	stdout, stderr, err := sh.Exec(ctx, cmd)
	output := strings.TrimSpace(stdout)
	if stderr != "" {
		if output != "" {
			output += "\n"
		}
		output += strings.TrimSpace(stderr)
	}
	if len(output) > 3000 {
		output = output[len(output)-3000:]
	}
	return err == nil, output
}

func detectTypecheckCommand(workingDir string) string {
	if _, err := os.Stat(filepathext.SmartJoin(workingDir, "tsconfig.json")); err == nil {
		return "npx tsc --noEmit"
	}
	if _, err := os.Stat(filepathext.SmartJoin(workingDir, "go.mod")); err == nil {
		return "go vet ./..."
	}
	if _, err := os.Stat(filepathext.SmartJoin(workingDir, "Cargo.toml")); err == nil {
		return "cargo check"
	}
	return ""
}

func detectLintCommand(workingDir string) string {
	if _, err := os.Stat(filepathext.SmartJoin(workingDir, ".golangci.yml")); err == nil {
		return "golangci-lint run"
	}
	if _, err := os.Stat(filepathext.SmartJoin(workingDir, ".eslintrc")); err == nil {
		return "npx eslint ."
	}
	if _, err := os.Stat(filepathext.SmartJoin(workingDir, "eslint.config")); err == nil {
		return "npx eslint ."
	}
	return ""
}

// Unused import guard
var _ = time.Sleep
