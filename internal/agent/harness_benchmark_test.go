package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/wal"
)

// =============================================================================
// Mode Simulation Framework
//
// Simulates realistic agent workflows for each TaskClassification tier
// and measures performance across the ModeSelector, LoopDetector,
// ProgressMonitor, TDDForcer, and WAL subsystems.
// =============================================================================

// modeSimResult holds timing and transition metrics for a simulated workflow.
type modeSimResult struct {
	Name            string
	Tier            string
	TotalTurns      int
	ModeTransitions []modeTransition
	Duration        time.Duration
	ForcedMessages  int
	FinalMode       AgentMode
}

type modeTransition struct {
	From AgentMode
	To   AgentMode
	Turn int
}

// runModeSimulation executes a sequence of tool calls through ModeSelector
// and records transitions and timing.
func runModeSimulation(name, tier string, toolSequence []string) modeSimResult {
	ms := NewModeSelector()
	start := time.Now()

	var transitions []modeTransition
	forcedCount := 0
	prevMode := ms.Current()

	for i, tool := range toolSequence {
		newMode, msg := ms.Transition(tool)
		if newMode != prevMode {
			transitions = append(transitions, modeTransition{
				From: prevMode,
				To:   newMode,
				Turn: i + 1,
			})
		}
		if msg != "" {
			forcedCount++
		}
		prevMode = newMode
	}

	return modeSimResult{
		Name:            name,
		Tier:            tier,
		TotalTurns:      ms.TotalTurns(),
		ModeTransitions: transitions,
		Duration:        time.Since(start),
		ForcedMessages:  forcedCount,
		FinalMode:       ms.Current(),
	}
}

// =============================================================================
// Tier 1: Short Horizon Workflows (score <= 4)
// =============================================================================

func BenchmarkModeSelector_ShortHorizon_FixBug(b *testing.B) {
	// Typical bug fix: locate → read → edit → verify → done
	tools := []string{"glob", "view", "view", "edit", "bash", "todos"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := runModeSimulation("fix-bug", "short", tools)
		if result.FinalMode != ModeVerify {
			b.Fatalf("expected VERIFY final mode, got %s", result.FinalMode)
		}
	}
}

func BenchmarkModeSelector_ShortHorizon_TypoFix(b *testing.B) {
	tools := []string{"grep", "view", "edit", "bash"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := runModeSimulation("typo-fix", "short", tools)
		_ = result
	}
}

// =============================================================================
// Tier 2: Mid Horizon Workflows (score 5-9)
// =============================================================================

func BenchmarkModeSelector_MidHorizon_AddFeature(b *testing.B) {
	// Feature: explore → plan → implement → verify
	tools := []string{
		"glob", "view", "view", "grep", // explore (4)
		"think", "todos", // plan (2)
		"view", "write", "edit", "edit", "multiedit", // execute (5)
		"bash", "bash", // verify (2)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := runModeSimulation("add-feature", "mid", tools)
		if len(result.ModeTransitions) < 2 {
			b.Fatalf("expected at least 2 mode transitions, got %d", len(result.ModeTransitions))
		}
	}
}

func BenchmarkModeSelector_MidHorizon_Refactor(b *testing.B) {
	tools := []string{
		"view", "view", "grep", "symbols", // explore
		"think", "todos", // plan
		"write", "edit", "multiedit", "bash", // execute
		"bash", // verify
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runModeSimulation("refactor", "mid", tools)
	}
}

func BenchmarkModeSelector_MidHorizon_StructuredData(b *testing.B) {
	// jq/yq heavy workflow
	tools := []string{
		"jq", "jq", "yq", "view", // explore structured data
		"think",         // plan
		"edit", "write", // execute
		"bash", "jq", // verify
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runModeSimulation("structured-data", "mid", tools)
	}
}

func BenchmarkModeSelector_MidHorizon_PatchApply(b *testing.B) {
	tools := []string{
		"view", "grep", // explore
		"apply_patch", // execute
		"bash",        // verify
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runModeSimulation("patch-apply", "mid", tools)
	}
}

// =============================================================================
// Tier 3: Long Horizon Workflows (score >= 10)
// =============================================================================

func BenchmarkModeSelector_LongHorizon_Greenfield(b *testing.B) {
	// Full project creation with worktrees, rules, handoff
	tools := []string{
		"glob", "ls", // explore
		"think", "think", "todos", "todos", // plan (extended)
		"worktree",                                                       // setup
		"rule_file",                                                      // create project rules
		"write", "write", "write", "write", "edit", "multiedit", "batch", // execute bulk
		"bash", "bash", "bash", // verify
		"handoff", // handoff
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := runModeSimulation("greenfield", "long_horizon", tools)
		if result.TotalTurns != len(tools) {
			b.Fatalf("expected %d turns, got %d", len(tools), result.TotalTurns)
		}
	}
}

func BenchmarkModeSelector_LongHorizon_CrossModule(b *testing.B) {
	// Cross-module refactoring with symbols, rollback, verify_edit
	tools := []string{
		"symbols", "symbols", "view", "view", "view", "grep", // deep explore
		"think", "todos", // plan
		"edit", "verify_edit", "edit", "verify_edit", "multiedit", // execute + inline verify
		"bash", "bash", // full verify
		"rollback",     // recovery
		"edit", "bash", // fix and re-verify
		"handoff",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runModeSimulation("cross-module", "long_horizon", tools)
	}
}

func BenchmarkModeSelector_LongHorizon_MultiAgent(b *testing.B) {
	// Workflow using agent tool for delegation
	tools := []string{
		"view", "grep", "symbols", // explore
		"think", "todos", // plan
		"agent",         // delegate to sub-agent
		"edit", "write", // execute
		"agent",        // another delegation
		"bash", "bash", // verify
		"handoff",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runModeSimulation("multi-agent", "long_horizon", tools)
	}
}

// =============================================================================
// LoopDetector Benchmarks — Per-Mode Stress
// =============================================================================

func BenchmarkLoopDetector_ExploreMode_NoLoop(b *testing.B) {
	d := NewLoopDetector(5)
	content := fantasy.ResponseContent{
		fantasy.ToolCallContent{ToolCallID: "1", ToolName: "view", Input: `{"file_path":"test.go"}`},
		fantasy.ToolResultContent{ToolCallID: "1", ToolName: "view", Result: fantasy.ToolResultOutputContentText{Text: "package main"}},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.AnalyzeStep(content, "")
		if d.WeightSum() > 0 {
			b.Fatalf("tool calls should not accumulate weight: got %d", d.WeightSum())
		}
		d.Reset()
	}
}

func BenchmarkLoopDetector_ExecuteMode_StuckLoop(b *testing.B) {
	d := NewLoopDetector(5)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.Reset()
		textContent := fantasy.ResponseContent{
			fantasy.TextContent{Text: "Let me think about this more carefully..."},
		}
		for j := 0; j < 6; j++ {
			d.AnalyzeStep(textContent, "")
		}
	}
}

func BenchmarkLoopDetector_VerifyMode_ReReadDetection(b *testing.B) {
	d := NewLoopDetector(5)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.Reset()
		for j := 0; j < 6; j++ {
			content := fantasy.ResponseContent{
				fantasy.ToolCallContent{ToolCallID: fmt.Sprintf("%d-%d", i, j), ToolName: "view", Input: `{"file_path":"/same/file.go"}`},
				fantasy.ToolResultContent{ToolCallID: fmt.Sprintf("%d-%d", i, j), ToolName: "view", Result: fantasy.ToolResultOutputContentText{Text: "same content"}},
			}
			d.AnalyzeStep(content, "/same/file.go")
		}
	}
}

// =============================================================================
// ProgressMonitor Benchmarks — Per-Mode Health
// =============================================================================

func BenchmarkProgressMonitor_ExploreMode_Healthy(b *testing.B) {
	m := NewProgressMonitor(5)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Reset()
		for j := 0; j < 4; j++ {
			m.RecordStep(true, 0, false)
		}
		result := m.Check()
		_ = result
	}
}

func BenchmarkProgressMonitor_ExecuteMode_Healthy(b *testing.B) {
	m := NewProgressMonitor(5)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Reset()
		for j := 0; j < 10; j++ {
			m.RecordStep(true, 2, false)
		}
		result := m.Check()
		if result.FilesModified == 0 {
			b.Fatalf("expected files modified, got %d", result.FilesModified)
		}
	}
}

func BenchmarkProgressMonitor_StaleDetection(b *testing.B) {
	m := NewProgressMonitor(3)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Reset()
		m.RecordStep(false, 0, false) // no tool call
		m.RecordStep(false, 0, false) // no tool call
		m.RecordStep(false, 0, false) // no tool call
		_ = m.IsStale()
	}
}

// =============================================================================
// TDDForcer Benchmarks — Mode Transition Costs
// =============================================================================

func BenchmarkTDDForcer_ActivationToCompletion(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f := NewTDDForcer()
		f.Activate()
		f.Transition("write", false) // write test
		f.Transition("bash", false)  // run test
		f.Transition("edit", false)  // implement
		f.Transition("bash", false)  // verify
		f.Transition("bash", false)  // final check
	}
}

func BenchmarkTDDForcer_AllowedToolsFilter(b *testing.B) {
	f := NewTDDForcer()
	f.Activate()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = f.IsToolAllowed("view")
		_ = f.IsToolAllowed("write")
		_ = f.IsToolAllowed("bash")
		_ = f.IsToolAllowed("think")
		_ = f.IsToolAllowed("jq")
	}
}

func BenchmarkTDDForcer_ErrorRecovery(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f := NewTDDForcer()
		f.Activate()
		f.Transition("write", false) // write test
		f.Transition("bash", true)   // test fails
		f.Transition("edit", false)  // fix
		f.Transition("bash", false)  // pass
	}
}

// =============================================================================
// WAL Benchmarks — Per-Mode Write Patterns
// =============================================================================

func BenchmarkWAL_ShortHorizon_MinimalWrites(b *testing.B) {
	tmpDir := b.TempDir()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w, err := wal.NewWAL(tmpDir, fmt.Sprintf("bench-short-%d", i))
		if err != nil {
			b.Fatal(err)
		}
		w.Append(wal.Entry{Operation: "edit", Path: "main.go", Diff: "test diff"})
		w.Append(wal.Entry{Operation: "edit", Path: "main.go", Diff: "test diff 2"})
		w.Checkpoint()

		w.Close()
		os.RemoveAll(filepath.Join(tmpDir, "wal"))
	}
}

func BenchmarkWAL_MidHorizon_BatchWrites(b *testing.B) {
	tmpDir := b.TempDir()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w, err := wal.NewWAL(tmpDir, fmt.Sprintf("bench-mid-%d", i))
		if err != nil {
			b.Fatal(err)
		}
		txID, _ := w.BeginTx()
		for j := 0; j < 5; j++ {
			w.Append(wal.Entry{
				Operation: "edit",
				Path:      fmt.Sprintf("file_%d.go", j),
				Diff:      "diff content",
				TxID:      txID,
			})
		}
		w.CommitTx(txID)
		w.Checkpoint()
		w.Close()
	}
}

func BenchmarkWAL_LongHorizon_CheckpointRecovery(b *testing.B) {
	tmpDir := b.TempDir()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w, err := wal.NewWAL(tmpDir, fmt.Sprintf("bench-long-%d", i))
		if err != nil {
			b.Fatal(err)
		}
		// Simulate long session with periodic checkpoints
		for j := 0; j < 25; j++ {
			w.Append(wal.Entry{
				Operation: "edit",
				Path:      fmt.Sprintf("file_%d.go", j),
				Diff:      fmt.Sprintf("diff %d", j),
			})
			if j%5 == 4 {
				w.Checkpoint()
			}
		}
		// Simulate recovery
		w.EntriesSince(10)
		w.Close()
	}
}

func BenchmarkWAL_TransactionRollback(b *testing.B) {
	tmpDir := b.TempDir()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w, err := wal.NewWAL(tmpDir, fmt.Sprintf("bench-rollback-%d", i))
		if err != nil {
			b.Fatal(err)
		}
		txID, _ := w.BeginTx()
		for j := 0; j < 10; j++ {
			w.Append(wal.Entry{
				Operation: "edit",
				Path:      fmt.Sprintf("file_%d.go", j),
				Diff:      "bad change",
				TxID:      txID,
			})
		}
		w.RollbackTx(txID)
		w.Close()
	}
}

func BenchmarkWAL_Replay(b *testing.B) {
	tmpDir := b.TempDir()

	// Pre-populate a WAL file for replay
	w, _ := wal.NewWAL(tmpDir, "replay-bench")
	for j := 0; j < 50; j++ {
		w.Append(wal.Entry{
			Seq:       j,
			Operation: "edit",
			Path:      fmt.Sprintf("file_%d.go", j),
			Diff:      fmt.Sprintf("diff content for entry %d with some realistic length", j),
		})
	}
	walPath := filepath.Join(tmpDir, "wal", "replay-bench.jsonl")
	w.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := wal.Replay(walPath)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// =============================================================================
// TaskClassification Benchmarks
// =============================================================================

func BenchmarkClassifyTask_Short(b *testing.B) {
	msgs := []string{
		"fix the typo in README.md",
		"change the color of the button",
		"fix failing test in auth_test.go",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := ClassifyTask(msgs[i%len(msgs)])
		if c.Tier == "long_horizon" {
			b.Fatalf("expected short, got %s (score=%d)", c.Tier, c.Score)
		}
	}
}

func BenchmarkClassifyTask_Mid(b *testing.B) {
	msgs := []string{
		"add authentication to the API and implement JWT tokens in multiple files",
		"refactor the database layer and add connection pooling",
		"implement the new feature with tests in the handler and service",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := ClassifyTask(msgs[i%len(msgs)])
		if c.Tier == "short" {
			b.Fatalf("expected mid or long, got %s (score=%d)", c.Tier, c.Score)
		}
	}
}

func BenchmarkClassifyTask_LongHorizon(b *testing.B) {
	msgs := []string{
		"restructure the entire project to use clean architecture across modules",
		"build from scratch a new microservice to handle the whole codebase migration",
		"investigate and figure out how to refactor the entire project for the new API",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := ClassifyTask(msgs[i%len(msgs)])
		if c.Tier == "short" {
			b.Fatalf("expected long_horizon, got %s (score=%d)", c.Tier, c.Score)
		}
	}
}

// =============================================================================
// Cross-Subsystem Integration Benchmarks
// Simulates a full agent step through all subsystems at once.
// =============================================================================

func BenchmarkIntegration_FullStep_ShortHorizon(b *testing.B) {
	ld := NewLoopDetector(5)
	pm := NewProgressMonitor(5)
	ms := NewModeSelector()

	toolCallContent := fantasy.ResponseContent{
		fantasy.ToolCallContent{ToolCallID: "1", ToolName: "edit", Input: `{"file":"main.go"}`},
		fantasy.ToolResultContent{ToolCallID: "1", ToolName: "edit", Result: fantasy.ToolResultOutputContentText{Text: "ok"}},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ld.AnalyzeStep(toolCallContent, "")
		pm.RecordStep(true, 1, false)
		ms.Transition("edit")
	}
}

func BenchmarkIntegration_FullStep_LongHorizon(b *testing.B) {
	ld := NewLoopDetector(5)
	pm := NewProgressMonitor(15)
	ms := NewModeSelector()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ld.Reset()
		pm.Reset()
		ms.Reset()

		// Simulate 30-step long horizon workflow
		steps := []struct {
			tool string
			text string
		}{
			{"glob", ""}, {"view", ""}, {"view", ""}, {"grep", ""}, {"symbols", ""},
			{"think", ""}, {"think", ""}, {"todos", ""},
			{"write", ""}, {"edit", ""}, {"edit", ""}, {"multiedit", ""},
			{"jq", ""}, {"yq", ""},
			{"bash", ""}, {"bash", ""},
			{"apply_patch", ""},
			{"rule_file", ""},
			{"bash", ""}, {"bash", ""},
			{"rollback", ""},
			{"edit", ""}, {"bash", ""},
			{"think", ""},
			{"worktree", ""},
			{"bash", ""}, {"bash", ""}, {"bash", ""},
			{"handoff", ""},
		}

		for _, step := range steps {
			var content fantasy.ResponseContent
			if step.text != "" {
				content = fantasy.ResponseContent{fantasy.TextContent{Text: step.text}}
			} else {
				content = fantasy.ResponseContent{
					fantasy.ToolCallContent{ToolCallID: step.tool, ToolName: step.tool, Input: "{}"},
					fantasy.ToolResultContent{ToolCallID: step.tool, ToolName: step.tool, Result: fantasy.ToolResultOutputContentText{Text: "result"}},
				}
			}

			ld.AnalyzeStep(content, "")
			pm.RecordStep(step.tool != "think" && step.text == "", 0, step.tool == "bash")
			ms.Transition(step.tool)
		}
	}
}

// =============================================================================
// Tool Dispatch Benchmarks — measures ModeSelector overhead per tool
// =============================================================================

func BenchmarkModeTransition_PerTool(b *testing.B) {
	// All tools that should be recognized by ModeSelector
	newTools := []string{"think", "jq", "yq", "apply_patch", "worktree", "rule_file"}
	existingTools := []string{"view", "glob", "grep", "ls", "sourcegraph", "edit", "write", "multiedit", "bash"}
	allTools := append(newTools, existingTools...)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ms := NewModeSelector()
		for _, tool := range allTools {
			ms.Transition(tool)
		}
	}
}

// =============================================================================
// Context Condensation Benchmarks
// Measures the overhead of proactive compaction on message arrays.
// =============================================================================

func BenchmarkContextCondensation_NoBloat(b *testing.B) {
	// Simulates messages well within budget — should be no-op
	msgs := make([]fantasy.Message, 20)
	for i := range msgs {
		msgs[i] = fantasy.Message{
			Role: fantasy.MessageRoleTool,
			Content: []fantasy.MessagePart{
				fantasy.ToolResultPart{
					ToolCallID: fmt.Sprintf("tc-%d", i),
					Output:     fantasy.ToolResultOutputContentText{Text: "short output"},
				},
			},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EstimateTokens(msgs)
	}
}

func BenchmarkContextCondensation_HighBloat(b *testing.B) {
	// Simulates bloated messages that would trigger compaction
	msgs := make([]fantasy.Message, 60)
	for i := range msgs {
		longText := string(make([]byte, 8000)) // ~2000 tokens each
		for j := range longText {
			longText = longText[:j] + "x"
		}
		msgs[i] = fantasy.Message{
			Role: fantasy.MessageRoleTool,
			Content: []fantasy.MessagePart{
				fantasy.ToolResultPart{
					ToolCallID: fmt.Sprintf("tc-%d", i),
					Output:     fantasy.ToolResultOutputContentText{Text: longText},
				},
			},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EstimateTokens(msgs)
	}
}

// =============================================================================
// WAL File I/O Benchmarks — real disk operations
// =============================================================================

func BenchmarkWAL_AppendThroughput(b *testing.B) {
	tmpDir := b.TempDir()
	w, err := wal.NewWAL(tmpDir, "throughput-bench")
	if err != nil {
		b.Fatal(err)
	}
	defer w.Close()

	entry := wal.Entry{
		Operation: "edit",
		Path:      "internal/agent/tools/test.go",
		Diff:      "--- a/test.go\n+++ b/test.go\n@@ -1,3 +1,3 @@\n package tools\n\n-func old() {}\n+func new() {}",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Append(entry)
	}
}

func BenchmarkWAL_ParallelCheckpoint(b *testing.B) {
	tmpDir := b.TempDir()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w, err := wal.NewWAL(tmpDir, fmt.Sprintf("par-%d", i))
		if err != nil {
			b.Fatal(err)
		}
		for j := 0; j < 10; j++ {
			w.Append(wal.Entry{Operation: "edit", Path: fmt.Sprintf("f%d.go", j), Diff: "d"})
		}
		w.Checkpoint()
		w.Close()
		os.Remove(filepath.Join(tmpDir, fmt.Sprintf("par-%d.wal", i)))
	}
}
