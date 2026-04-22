package agent

import (
	"testing"

	"charm.land/fantasy"
)

func TestLoopDetector_AnalyzeStep(t *testing.T) {
	t.Run("no intervention for tool calls", func(t *testing.T) {
		d := NewLoopDetector(5)
		content := fantasy.ResponseContent{
			fantasy.ToolCallContent{ToolCallID: "1", ToolName: "bash", Input: `{"command":"ls"}`},
			fantasy.ToolResultContent{ToolCallID: "1", ToolName: "bash", Result: fantasy.ToolResultOutputContentText{Text: "file.go"}},
		}
		level, _ := d.AnalyzeStep(content, "")
		if level != InterventionNone {
			t.Errorf("expected none, got %v", level)
		}
	})

	t.Run("thought without action accumulates weight", func(t *testing.T) {
		d := NewLoopDetector(5)
		textContent := fantasy.ResponseContent{
			fantasy.TextContent{Text: "Let me think about this..."},
		}
		d.AnalyzeStep(textContent, "")
		d.AnalyzeStep(textContent, "")
		d.AnalyzeStep(textContent, "")
		d.AnalyzeStep(textContent, "")
		if d.WeightSum() < forcedActionThreshold {
			t.Errorf("expected weight >= %d after 4 thought-only steps, got %d", forcedActionThreshold, d.WeightSum())
		}
	})

	t.Run("reset clears state", func(t *testing.T) {
		d := NewLoopDetector(5)
		textContent := fantasy.ResponseContent{
			fantasy.TextContent{Text: "thinking..."},
		}
		d.AnalyzeStep(textContent, "")
		d.Reset()
		if d.WeightSum() != 0 {
			t.Errorf("expected 0 weight after reset, got %d", d.WeightSum())
		}
	})
}

func TestLoopDetector_ReReadingDetection(t *testing.T) {
	d := NewLoopDetector(5)

	toolContent := fantasy.ResponseContent{
		fantasy.ToolCallContent{ToolCallID: "1", ToolName: "view", Input: `{"file_path":"a.go"}`},
		fantasy.ToolResultContent{ToolCallID: "1", ToolName: "view", Result: fantasy.ToolResultOutputContentText{Text: "content"}},
	}

	d.AnalyzeStep(toolContent, "a.go")
	d.AnalyzeStep(toolContent, "b.go")
	level, signals := d.AnalyzeStep(toolContent, "a.go")

	found := false
	for _, s := range signals {
		if s == SignalReReadingSameFile {
			found = true
		}
	}
	if !found {
		t.Errorf("expected ReReadingSameFile signal, got signals: %v", signals)
	}

	_ = level
}

func TestLoopDetector_SecondGuessing(t *testing.T) {
	d := NewLoopDetector(5)

	textContent := fantasy.ResponseContent{
		fantasy.TextContent{Text: "Actually, wait, but what if the approach is wrong?"},
	}

	level, signals := d.AnalyzeStep(textContent, "")
	found := false
	for _, s := range signals {
		if s == SignalSecondGuessing {
			found = true
		}
	}
	if !found {
		t.Errorf("expected SecondGuessing signal, got signals: %v", signals)
	}
	_ = level
}

func TestForcedMessage(t *testing.T) {
	msg := ForcedMessage(InterventionForcedAction)
	if msg == "" {
		t.Error("expected non-empty message for ForcedAction")
	}
	msg = ForcedMessage(InterventionNone)
	if msg != "" {
		t.Error("expected empty message for None")
	}
}

func TestTDDForcer(t *testing.T) {
	t.Run("inactive by default", func(t *testing.T) {
		f := NewTDDForcer()
		if f.IsActive() {
			t.Error("expected inactive by default")
		}
	})

	t.Run("activate sets write test state", func(t *testing.T) {
		f := NewTDDForcer()
		f.Activate()
		if f.State() != TDDWriteTest {
			t.Errorf("expected TDDWriteTest, got %v", f.State())
		}
	})

	t.Run("transition through full TDD cycle", func(t *testing.T) {
		f := NewTDDForcer()
		f.Activate()

		if f.State() != TDDWriteTest {
			t.Fatalf("expected TDDWriteTest, got %v", f.State())
		}

		f.Transition("write", false)
		if f.State() != TDDRunTest {
			t.Errorf("expected TDDRunTest after write, got %v", f.State())
		}

		f.Transition("bash", false)
		if f.State() != TDDImplement {
			t.Errorf("expected TDDImplement after bash, got %v", f.State())
		}

		f.Transition("edit", false)
		if f.State() != TDDVerify {
			t.Errorf("expected TDDVerify after edit, got %v", f.State())
		}

		f.Transition("bash", false)
		if f.State() != TDDExtend {
			t.Errorf("expected TDDExtend after bash verify, got %v", f.State())
		}
	})

	t.Run("error in verify goes back to implement", func(t *testing.T) {
		f := NewTDDForcer()
		f.Activate()
		f.Transition("write", false)
		f.Transition("bash", false)
		f.Transition("edit", false)
		if f.State() != TDDVerify {
			t.Fatalf("expected TDDVerify, got %v", f.State())
		}
		f.Transition("bash", true) // error
		if f.State() != TDDImplement {
			t.Errorf("expected TDDImplement on verify error, got %v", f.State())
		}
	})

	t.Run("allowed tools per state", func(t *testing.T) {
		f := NewTDDForcer()
		if f.AllowedTools() != nil {
			t.Error("expected nil allowed tools when inactive")
		}
		f.Activate()
		if !f.IsToolAllowed("write") {
			t.Error("write should be allowed in WriteTest state")
		}
		if f.IsToolAllowed("bash") {
			t.Error("bash should not be allowed in WriteTest state")
		}
	})

	t.Run("force message", func(t *testing.T) {
		f := NewTDDForcer()
		if f.ForceMessage() != "" {
			t.Error("expected empty message when inactive")
		}
		f.Activate()
		if f.ForceMessage() == "" {
			t.Error("expected non-empty message when active")
		}
	})

	t.Run("reset deactivates", func(t *testing.T) {
		f := NewTDDForcer()
		f.Activate()
		f.Reset()
		if f.IsActive() {
			t.Error("expected inactive after reset")
		}
	})
}

func TestProgressMonitor(t *testing.T) {
	t.Run("healthy with file modifications", func(t *testing.T) {
		m := NewProgressMonitor(10)
		m.RecordStep(true, 1, false)
		m.RecordStep(true, 1, false)
		result := m.Check()
		if result.Health != ProgressHealthy {
			t.Errorf("expected healthy, got %v", result.Health)
		}
	})

	t.Run("stale with no tool calls", func(t *testing.T) {
		m := NewProgressMonitor(3)
		m.RecordStep(false, 0, false) // thought only
		m.RecordStep(false, 0, false)
		m.RecordStep(false, 0, false)
		m.RecordStep(false, 0, false)
		result := m.Check()
		if result.Health != ProgressStale {
			t.Errorf("expected stale, got %v", result.Health)
		}
	})

	t.Run("reset clears state", func(t *testing.T) {
		m := NewProgressMonitor(10)
		m.RecordStep(false, 0, false)
		m.Reset()
		if m.TotalSteps() != 0 {
			t.Errorf("expected 0 steps after reset, got %d", m.TotalSteps())
		}
	})
}

func TestModeSelector(t *testing.T) {
	t.Run("starts in explore", func(t *testing.T) {
		s := NewModeSelector()
		if s.Current() != ModeExplore {
			t.Errorf("expected Explore, got %v", s.Current())
		}
	})

	t.Run("transitions to execute on file modification", func(t *testing.T) {
		s := NewModeSelector()
		mode, _ := s.Transition("edit")
		if mode != ModeExecute {
			t.Errorf("expected Execute after edit, got %v", mode)
		}
	})

	t.Run("transitions to verify on command", func(t *testing.T) {
		s := NewModeSelector()
		s.Transition("edit") // get to execute
		mode, _ := s.Transition("bash")
		if mode != ModeVerify {
			t.Errorf("expected Verify after bash in execute, got %v", mode)
		}
	})

	t.Run("forced transition from explore", func(t *testing.T) {
		s := NewModeSelector()
		// view is a read tool, stays in explore. After 5 turns it should force to execute.
		_, msg := s.Transition("view")
		if msg != "" {
			t.Errorf("no message expected on turn 1, got: %s", msg)
		}
		s.Transition("view")
		s.Transition("view")
		s.Transition("view")
		s.Transition("view") // 5th turn in explore → budget is 5, triggers at >=5
		mode, msg := s.Transition("view")
		_ = mode
		// On the 6th call the budget check should have already fired on the 5th
		// The mode should have been forced to Execute on the 5th turn
		// Let's verify by checking after enough turns
		s2 := NewModeSelector()
		for i := 0; i < 6; i++ {
			s2.Transition("view")
		}
		if s2.Current() != ModeExecute {
			t.Errorf("expected Execute after 6 explore turns, got %v", s2.Current())
		}
	})

	t.Run("reset returns to explore", func(t *testing.T) {
		s := NewModeSelector()
		s.Transition("edit")
		s.Reset()
		if s.Current() != ModeExplore {
			t.Errorf("expected Explore after reset, got %v", s.Current())
		}
	})
}

func TestClassifyTask(t *testing.T) {
	t.Run("simple fix is short", func(t *testing.T) {
		c := ClassifyTask("fix the typo in README.md")
		if c.Tier != "short" {
			t.Errorf("expected short, got %s (score %d)", c.Tier, c.Score)
		}
	})

	t.Run("multi-file feature is mid", func(t *testing.T) {
		c := ClassifyTask("add authentication to the API endpoints across multiple files")
		if c.Tier == "short" {
			t.Errorf("expected mid or long, got %s (score %d)", c.Tier, c.Score)
		}
	})

	t.Run("greenfield is long", func(t *testing.T) {
		c := ClassifyTask("create an entirely new project with a complex architecture, investigate the best approach")
		if c.Tier != "long_horizon" {
			t.Errorf("expected long_horizon, got %s (score %d)", c.Tier, c.Score)
		}
	})
}
