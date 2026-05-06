package agent

// ProgressHealth represents the health status of agent progress.
type ProgressHealth int

const (
	ProgressHealthy ProgressHealth = iota // Agent is making forward progress
	ProgressWarning                       // No files modified recently
	ProgressStale                         // Agent is stuck — no action taken
)

// String returns a human-readable label for the progress health.
func (h ProgressHealth) String() string {
	switch h {
	case ProgressHealthy:
		return "HEALTHY"
	case ProgressWarning:
		return "WARNING"
	case ProgressStale:
		return "STALE"
	default:
		return "UNKNOWN"
	}
}

// HeartbeatResult contains the outcome of a progress heartbeat check.
type HeartbeatResult struct {
	Health               ProgressHealth
	Message              string
	FilesModified        int
	StepsSinceLastAction int
}

// staleMessages maps health levels to injected messages.
var staleMessages = map[ProgressHealth]string{
	ProgressWarning: "PROGRESS WARNING: No files modified in recent steps. You should be making code changes. If uncertain, write a test.",
	ProgressStale:   "STALE DETECTED: You have not modified any files or run any commands recently. You MUST take concrete action now. Modify a file or run a command this turn.",
}

// ProgressMonitor tracks whether the agent is making forward progress
// by monitoring file modifications, verification runs, and consecutive
// thought-only turns (reasoning without tool calls).
type ProgressMonitor struct {
	interval             int // steps between heartbeat checks
	lastHeartbeatStep    int
	lastFileModStep      int
	lastVerificationStep int
	totalSteps           int
	consecutiveThought   int // consecutive steps with zero tool calls
}

// NewProgressMonitor creates a monitor with the given heartbeat interval.
// The interval is the number of steps between automatic progress checks.
func NewProgressMonitor(interval int) *ProgressMonitor {
	return &ProgressMonitor{
		interval: interval,
	}
}

// RecordStep records a completed agent step.
//
// Parameters:
//   - toolCallsMade: whether any tool calls were made in this step
//   - filesModified: number of files modified in this step
//   - verificationRun: whether a build/test/lint command was run
func (m *ProgressMonitor) RecordStep(toolCallsMade bool, filesModified int, verificationRun bool) {
	m.totalSteps++

	if !toolCallsMade {
		m.consecutiveThought++
	} else {
		m.consecutiveThought = 0
	}

	if filesModified > 0 {
		m.lastFileModStep = m.totalSteps
	}

	if verificationRun {
		m.lastVerificationStep = m.totalSteps
	}
}

// Check performs a heartbeat check and returns the current health status.
// Call this every N steps (based on interval) or when you need to check progress.
func (m *ProgressMonitor) Check() HeartbeatResult {
	// Always healthy if we haven't reached the first interval
	if m.totalSteps < m.interval {
		return HeartbeatResult{
			Health:        ProgressHealthy,
			FilesModified: m.totalSteps - m.lastFileModStep,
		}
	}

	stepsSinceLastAction := m.totalSteps - m.lastFileModStep
	consecutiveThought := m.consecutiveThought

	result := HeartbeatResult{
		StepsSinceLastAction: stepsSinceLastAction,
		FilesModified:        m.lastFileModStep,
	}

	// Check for stale: no file modifications and no tool calls for too long
	if consecutiveThought >= 3 && stepsSinceLastAction >= m.interval {
		result.Health = ProgressStale
		result.Message = staleMessages[ProgressStale]
		return result
	}

	// Check for warning: no file modifications recently
	if stepsSinceLastAction >= m.interval/2 {
		result.Health = ProgressWarning
		result.Message = staleMessages[ProgressWarning]
		return result
	}

	result.Health = ProgressHealthy
	return result
}

// ShouldCheck returns true if a heartbeat check should be performed
// based on the configured interval.
func (m *ProgressMonitor) ShouldCheck() bool {
	if m.interval <= 0 {
		return false
	}
	return m.totalSteps > 0 && m.totalSteps%m.interval == 0
}

// IsStale is a convenience method that returns true if the agent
// has had no file modifications for more than the interval threshold.
func (m *ProgressMonitor) IsStale() bool {
	if m.totalSteps == 0 {
		return false
	}
	return (m.totalSteps - m.lastFileModStep) > m.interval
}

// Reset resets the monitor state, typically at the start of a new session.
func (m *ProgressMonitor) Reset() {
	m.lastHeartbeatStep = 0
	m.lastFileModStep = 0
	m.lastVerificationStep = 0
	m.totalSteps = 0
	m.consecutiveThought = 0
}

// TotalSteps returns the total number of steps recorded.
func (m *ProgressMonitor) TotalSteps() int {
	return m.totalSteps
}

// ConsecutiveThoughtTurns returns the number of consecutive steps with no tool calls.
func (m *ProgressMonitor) ConsecutiveThoughtTurns() int {
	return m.consecutiveThought
}
