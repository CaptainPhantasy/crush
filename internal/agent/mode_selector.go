package agent

import (
	"fmt"
	"strings"
)

// AgentMode represents the current operational mode of the agent.
type AgentMode int

const (
	ModeExplore AgentMode = iota // Reading codebase, understanding structure
	ModePlan                     // Deciding approach, breaking into steps
	ModeExecute                  // Writing code, editing files
	ModeVerify                   // Running tests, checking build
	ModeDone                     // Task complete
)

// String returns a human-readable label for the agent mode.
func (m AgentMode) String() string {
	switch m {
	case ModeExplore:
		return "EXPLORE"
	case ModePlan:
		return "PLAN"
	case ModeExecute:
		return "EXECUTE"
	case ModeVerify:
		return "VERIFY"
	case ModeDone:
		return "DONE"
	default:
		return "UNKNOWN"
	}
}

// modeTransitionMessages maps forced transitions to their injected messages.
var modeTransitionMessages = map[AgentMode]string{
	ModeExecute: "Exploration or planning budget spent. You must act now. If uncertain, write a test first.",
}

// modeMaxTurns defines the maximum consecutive turns allowed in each mode
// before a forced transition occurs. 0 means unlimited.
var modeMaxTurns = map[AgentMode]int{
	ModeExplore: 5,
	ModePlan:    3,
	ModeExecute: 0, // unlimited while making progress
	ModeVerify:  3,
	ModeDone:    0,
}

// fileModifyingTools are tools that indicate the agent is in execute mode.
var fileModifyingTools = map[string]bool{
	"write":     true,
	"edit":      true,
	"multiedit": true,
}

// commandTools are tools that run commands, indicating verification.
var commandTools = map[string]bool{
	"bash": true,
}

// readTools are tools that read information, indicating exploration/planning.
var readTools = map[string]bool{
	"view":        true,
	"glob":        true,
	"grep":        true,
	"ls":          true,
	"sourcegraph": true,
}

// ModeSelector tracks the agent's operational mode and enforces transitions
// when the agent exceeds its budget for a given mode.
type ModeSelector struct {
	current      AgentMode
	turnsInState int
	totalTurns   int
}

// NewModeSelector creates a mode selector starting in Explore mode.
func NewModeSelector() *ModeSelector {
	return &ModeSelector{
		current: ModeExplore,
	}
}

// Current returns the current agent mode.
func (s *ModeSelector) Current() AgentMode {
	return s.current
}

// TurnsInState returns how many consecutive turns the agent has spent
// in the current mode.
func (s *ModeSelector) TurnsInState() int {
	return s.turnsInState
}

// TotalTurns returns the total number of turns across all modes.
func (s *ModeSelector) TotalTurns() int {
	return s.totalTurns
}

// Transition updates the mode based on the tool that was just used.
// Returns the new mode and an optional forced message.
func (s *ModeSelector) Transition(toolName string) (AgentMode, string) {
	s.totalTurns++
	s.turnsInState++

	// Infer mode from tool usage
	inferredMode := s.inferMode(toolName)

	// If the inferred mode is different from current, transition
	if inferredMode != s.current && inferredMode > s.current {
		s.current = inferredMode
		s.turnsInState = 1
	}

	// Check for forced transitions
	if msg := s.checkBudget(); msg != "" {
		return s.current, msg
	}

	return s.current, ""
}

// ForceTransition forces a transition to a specific mode, returning
// the forced message to inject.
func (s *ModeSelector) ForceTransition() (AgentMode, string) {
	msg := s.checkBudget()
	if msg != "" {
		return s.current, msg
	}
	return s.current, ""
}

// checkBudget checks if the current mode has exceeded its turn budget
// and forces a transition if so.
func (s *ModeSelector) checkBudget() string {
	maxTurns, ok := modeMaxTurns[s.current]
	if !ok || maxTurns == 0 {
		return ""
	}

	if s.turnsInState >= maxTurns {
		// Force transition to Execute
		if s.current != ModeExecute && s.current != ModeDone {
			forceMsg := modeTransitionMessages[ModeExecute]
			if forceMsg == "" {
				forceMsg = fmt.Sprintf("Budget for %s mode exceeded (%d turns). You must act now.", s.current, maxTurns)
			}
			s.current = ModeExecute
			s.turnsInState = 1
			return forceMsg
		}
	}

	return ""
}

// inferMode determines the likely mode based on which tool was used.
func (s *ModeSelector) inferMode(toolName string) AgentMode {
	tool := strings.ToLower(toolName)

	if fileModifyingTools[tool] {
		return ModeExecute
	}

	if commandTools[tool] {
		// Running commands could be verify or execute
		// If we're already past explore, it's likely verify
		if s.current >= ModeExecute {
			return ModeVerify
		}
		return ModeExecute
	}

	if readTools[tool] {
		if s.current <= ModePlan {
			return ModeExplore
		}
		// Reading during execute is still execute
		return s.current
	}

	// Default: stay in current mode
	return s.current
}

// Reset resets the mode selector to Explore mode.
func (s *ModeSelector) Reset() {
	s.current = ModeExplore
	s.turnsInState = 0
	s.totalTurns = 0
}

// TaskClassification represents the complexity tier of a task.
type TaskClassification struct {
	Tier              string // "short", "mid", or "long_horizon"
	Score             int
	SessionBudget     int // suggested max tool calls
	CheckpointEvery   int // steps between checkpoints (0 = none)
	HeartbeatInterval int // steps between progress checks
}

// ClassifyTask classifies a task based on signals from the user's initial message.
// Returns a TaskClassification with the complexity tier and logistics.
//
// Scoring:
//
//	scope: single_file=1, two_to_five=2, six_plus=3, cross_module=4, cross_project=5
//	intent: fix_bug=1, add_feature=2, refactor=3, architecture=4, greenfield=5
//	uncertainty: clear_spec=1, partial_spec=2, ambiguous=3, exploratory=4
func ClassifyTask(userMessage string) TaskClassification {
	score := classifyScope(userMessage) + classifyIntent(userMessage) + classifyUncertainty(userMessage)

	switch {
	case score <= 4:
		return TaskClassification{
			Tier:              "short",
			Score:             score,
			SessionBudget:     15,
			CheckpointEvery:   0,
			HeartbeatInterval: 5,
		}
	case score <= 9:
		return TaskClassification{
			Tier:              "mid",
			Score:             score,
			SessionBudget:     60,
			CheckpointEvery:   15,
			HeartbeatInterval: 10,
		}
	default:
		return TaskClassification{
			Tier:              "long_horizon",
			Score:             score,
			SessionBudget:     200,
			CheckpointEvery:   25,
			HeartbeatInterval: 15,
		}
	}
}

func classifyScope(msg string) int {
	lower := strings.ToLower(msg)
	// Heuristics based on message content
	switch {
	case strings.Contains(lower, "entire project") || strings.Contains(lower, "whole codebase"):
		return 5
	case strings.Contains(lower, "across modules") || strings.Contains(lower, "cross-module"):
		return 4
	case strings.Contains(lower, "multiple files") || strings.Contains(lower, "several files"):
		return 3
	case strings.Contains(lower, " in ") && strings.Contains(lower, " and "):
		return 2
	default:
		return 1
	}
}

func classifyIntent(msg string) int {
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "create") || strings.Contains(lower, "build from scratch") || strings.Contains(lower, "new project"):
		return 5
	case strings.Contains(lower, "refactor") || strings.Contains(lower, "restructure") || strings.Contains(lower, "reorganize"):
		return 3
	case strings.Contains(lower, "add") || strings.Contains(lower, "implement") || strings.Contains(lower, "feature"):
		return 2
	case strings.Contains(lower, "fix") || strings.Contains(lower, "bug") || strings.Contains(lower, "error"):
		return 1
	default:
		return 3
	}
}

func classifyUncertainty(msg string) int {
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "explore") || strings.Contains(lower, "investigate") || strings.Contains(lower, "figure out"):
		return 4
	case strings.Contains(lower, "maybe") || strings.Contains(lower, "not sure") || strings.Contains(lower, "might"):
		return 3
	case strings.Contains(lower, "how to") || strings.Contains(lower, "what is the best"):
		return 2
	default:
		return 1
	}
}
