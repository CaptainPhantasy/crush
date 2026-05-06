package agent

// TDDState represents the current state in the TDD forcer protocol.
type TDDState int

const (
	TDDInactive  TDDState = iota
	TDDWriteTest          // Must write a failing test
	TDDRunTest            // Must run the test and confirm it fails
	TDDImplement          // Must write minimum code to pass
	TDDVerify             // Must run test and confirm it passes
	TDDExtend             // Task not complete — write next failing test
)

// String returns a human-readable label for the TDD state.
func (s TDDState) String() string {
	switch s {
	case TDDInactive:
		return "INACTIVE"
	case TDDWriteTest:
		return "WRITE_TEST"
	case TDDRunTest:
		return "RUN_TEST"
	case TDDImplement:
		return "IMPLEMENT"
	case TDDVerify:
		return "VERIFY"
	case TDDExtend:
		return "EXTEND"
	default:
		return "UNKNOWN"
	}
}

// tddStateMessages maps each TDD state to the instruction the model receives.
var tddStateMessages = map[TDDState]string{
	TDDWriteTest: "TDD STEP 1 — WRITE TEST: Create or modify a test file. The test must be specific to the task at hand with an assertion that will fail with current code. No implementation code. No reasoning about implementation.",
	TDDRunTest:   "TDD STEP 2 — RUN TEST: Run the test. Must show test failing. If test passes unexpectedly, adjust the test. Do NOT start implementing.",
	TDDImplement: "TDD STEP 3 — IMPLEMENT: Write minimum code to pass the test. Minimum viable implementation. Not the 'right' architecture. Not the 'elegant' solution. The simplest thing that makes the test green. No refactoring. No over-engineering.",
	TDDVerify:    "TDD STEP 4 — VERIFY: Run the test again. Must show test passing. If it still fails, go back to step 3. Do NOT go back to reasoning about the approach.",
	TDDExtend:    "TDD STEP 5 — EXTEND: If task is not complete, write the NEXT failing test. Same protocol: test → fail → implement → pass. One micro-behavior at a time.",
}

// toolStateTransitions maps (toolName, currentState) → nextState.
// This determines which tools are valid in each TDD state and how they
// transition the protocol forward.
var toolStateTransitions = map[TDDState]map[string]TDDState{
	TDDWriteTest: {
		"write":     TDDRunTest, // Created test file → move to run
		"edit":      TDDRunTest, // Modified test file → move to run
		"multiedit": TDDRunTest, // Modified test file → move to run
	},
	TDDRunTest: {
		"bash": TDDImplement, // Ran command (presumably test) → move to implement
	},
	TDDImplement: {
		"write":     TDDVerify, // Wrote implementation → move to verify
		"edit":      TDDVerify, // Edited implementation → move to verify
		"multiedit": TDDVerify, // Edited implementation → move to verify
	},
	TDDVerify: {
		"bash": TDDExtend, // Ran command (presumably test) → move to extend or done
	},
	TDDExtend: {
		"write":     TDDRunTest, // Wrote next test → move to run
		"edit":      TDDRunTest, // Modified next test → move to run
		"multiedit": TDDRunTest, // Modified next test → move to run
	},
}

// fileCreatingTools are tools that create files, indicating progress.
var fileCreatingTools = map[string]bool{
	"write":     true,
	"edit":      true,
	"multiedit": true,
}

// commandRunningTools are tools that run commands.
var commandRunningTools = map[string]bool{
	"bash": true,
}

// TDDForcer enforces a strict test-driven development protocol when the
// agent has been detected in a hesitation loop. Once activated, the model
// MUST follow the TDD sequence: write test → run test → implement → verify.
type TDDForcer struct {
	state     TDDState
	stepCount int
}

// NewTDDForcer creates a TDD forcer in inactive state.
func NewTDDForcer() *TDDForcer {
	return &TDDForcer{state: TDDInactive}
}

// Activate activates the TDD protocol, starting at the WriteTest state.
func (f *TDDForcer) Activate() {
	f.state = TDDWriteTest
	f.stepCount = 0
}

// IsActive returns whether the TDD protocol is currently enforcing.
func (f *TDDForcer) IsActive() bool {
	return f.state != TDDInactive
}

// State returns the current TDD state.
func (f *TDDForcer) State() TDDState {
	return f.state
}

// ForceMessage returns the instruction message for the current TDD state.
// Returns empty string if inactive.
func (f *TDDForcer) ForceMessage() string {
	if f.state == TDDInactive {
		return ""
	}
	return tddStateMessages[f.state]
}

// Transition advances the TDD state machine based on the tool that was
// just executed and whether it resulted in an error.
//
// Parameters:
//   - toolName: the name of the tool that was just executed
//   - hadError: whether the tool execution resulted in an error
//
// Returns the new TDDState after transition.
func (f *TDDForcer) Transition(toolName string, hadError bool) TDDState {
	if f.state == TDDInactive {
		return TDDInactive
	}

	f.stepCount++

	// On error in verify state, go back to implement
	if hadError && f.state == TDDVerify {
		f.state = TDDImplement
		return f.state
	}

	// On error in implement state, stay in implement
	if hadError && f.state == TDDImplement {
		return f.state
	}

	// Look up transition for current state + tool
	transitions, ok := toolStateTransitions[f.state]
	if !ok {
		return f.state
	}

	nextState, ok := transitions[toolName]
	if !ok {
		// Tool not valid for current state — stay in current state
		// but don't block the tool, just don't advance
		return f.state
	}

	f.state = nextState
	return f.state
}

// AllowedTools returns the set of tool names allowed in the current TDD state.
// Returns nil if inactive (all tools allowed).
func (f *TDDForcer) AllowedTools() []string {
	if f.state == TDDInactive {
		return nil
	}

	switch f.state {
	case TDDWriteTest, TDDExtend:
		return []string{"write", "edit", "multiedit", "view", "glob", "grep", "ls"}
	case TDDRunTest:
		return []string{"bash", "view"}
	case TDDImplement:
		return []string{"write", "edit", "multiedit", "view", "glob", "grep", "ls"}
	case TDDVerify:
		return []string{"bash", "view"}
	default:
		return nil
	}
}

// IsToolAllowed checks if a specific tool is allowed in the current TDD state.
func (f *TDDForcer) IsToolAllowed(toolName string) bool {
	allowed := f.AllowedTools()
	if allowed == nil {
		return true
	}
	for _, t := range allowed {
		if t == toolName {
			return true
		}
	}
	return false
}

// Reset deactivates the TDD protocol and resets state.
func (f *TDDForcer) Reset() {
	f.state = TDDInactive
	f.stepCount = 0
}

// StepCount returns how many steps have been taken in the current TDD cycle.
func (f *TDDForcer) StepCount() int {
	return f.stepCount
}
