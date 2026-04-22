package tools

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/permission"
	"github.com/charmbracelet/crush/internal/symbols"
)

// SymbolsParams holds parameters for the symbols tool.
type SymbolsParams struct {
	Path        string `json:"path,omitempty" description:"Directory or file path to query"`
	NamePattern string `json:"name_pattern,omitempty" description:"Regex pattern to match symbol names"`
	Kind        string `json:"kind,omitempty" description:"Filter by kind: function, type, interface, variable, constant, method, class"`
	Depth       int    `json:"depth,omitempty" description:"Directory traversal depth (default 1)"`
}

const SymbolsToolName = "symbols"

//go:embed symbols.md
var symbolsDescription []byte

// NewSymbolsTool creates a tool for querying the structural code index.
func NewSymbolsTool(
	permissions permission.Service,
	workingDir string,
	idx *symbols.Index,
) fantasy.AgentTool {
	return fantasy.NewParallelAgentTool(
		SymbolsToolName,
		FirstLineDescription(symbolsDescription),
		func(ctx context.Context, params SymbolsParams, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
			if idx == nil {
				return fantasy.NewTextErrorResponse("Symbol index not available"), nil
			}

			if params.Path != "" && !strings.HasPrefix(params.Path, "/") {
				params.Path = workingDir + "/" + params.Path
			}

			if params.Depth == 0 {
				params.Depth = 1
			}

			results, err := idx.Query(symbols.QueryParams{
				Path:        params.Path,
				NamePattern: params.NamePattern,
				Kind:        params.Kind,
				Depth:       params.Depth,
			})
			if err != nil {
				return fantasy.NewTextErrorResponse(fmt.Sprintf("Query failed: %v", err)), nil
			}

			if len(results) == 0 {
				return fantasy.NewTextResponse("No symbols found matching the query."), nil
			}

			// Format results
			var sb strings.Builder
			for _, sym := range results {
				sb.WriteString(fmt.Sprintf("%s:%d %s %s", sym.File, sym.Line, sym.Kind, sym.Name))
				if sym.Signature != "" {
					sb.WriteString(fmt.Sprintf(" %s", sym.Signature))
				}
				if sym.Receiver != "" {
					sb.WriteString(fmt.Sprintf(" [receiver: %s]", sym.Receiver))
				}
				sb.WriteString("\n")
			}

			metadata, _ := json.Marshal(map[string]any{
				"count":   len(results),
				"symbols": results,
			})

			return fantasy.WithResponseMetadata(
				fantasy.NewTextResponse(sb.String()),
				metadata,
			), nil
		},
	)
}
