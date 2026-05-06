package agent

import (
	"strings"

	"charm.land/fantasy"
)

// HesitationSignal represents a detectable hesitation pattern in model behavior.
type HesitationSignal int

const (
	// SignalThoughtWithoutAction indicates the model produced reasoning but invoked zero tools.
	SignalThoughtWithoutAction HesitationSignal = iota
	// SignalSelfContradiction indicates the model contradicts its own prior reasoning without new evidence.
	SignalSelfContradiction
	// SignalReReadingSameFile indicates the model re-reads a file it already read in recent turns.
	SignalReReadingSameFile
	// SignalProposingWithoutDoing indicates the model lists options but doesn't pick one.
	SignalProposingWithoutDoing
	// SignalSecondGuessing indicates the model says "actually", "wait", "but what if" after committing.
	SignalSecondGuessing
)

// hesitationsWeight maps each signal to its accumulation weight.
var hesitationsWeight = map[HesitationSignal]int{
	SignalThoughtWithoutAction:  1,
	SignalSelfContradiction:     2,
	SignalReReadingSameFile:     1,
	SignalProposingWithoutDoing: 2,
	SignalSecondGuessing:        3,
}

// InterventionLevel represents the severity of anti-paralysis intervention.
type InterventionLevel int

const (
	InterventionNone         InterventionLevel = iota // No intervention needed
	InterventionForcedAction                          // Model must make a concrete code change
	InterventionTDDForced                             // Switch to test-driven mode
	InterventionExecuteOnly                           // Reasoning disabled, tool-only output
)

// String returns a human-readable label for the intervention level.
func (l InterventionLevel) String() string {
	switch l {
	case InterventionForcedAction:
		return "FORCED_ACTION"
	case InterventionTDDForced:
		return "TDD_FORCED"
	case InterventionExecuteOnly:
		return "EXECUTE_ONLY"
	default:
		return "NONE"
	}
}

// forcedMessages maps intervention levels to messages injected into the agent loop.
var forcedMessages = map[InterventionLevel]string{
	InterventionForcedAction: "FORCED ACTION: You have hesitated. You must now make a concrete code change. Pick the most likely correct approach. If unsure, write a test first.",
	InterventionTDDForced:    "TDD FORCED: You have second-guessed yourself twice. Switching to test-driven mode. You MUST: 1. Write a failing test that defines the expected behavior. 2. Run it and confirm it fails. 3. Write the minimum code to make it pass. 4. Run it and confirm it passes. You may NOT reason about the approach further until the test is written.",
	InterventionExecuteOnly:  "EXECUTE-ONLY MODE: Reasoning disabled for next 3 turns. You may only: write code, run commands, read files. No prose. No weighing options. Write the simplest thing that could work. Ship it.",
}

// InterventionThresholds defines the weight thresholds that trigger each intervention level.
const (
	forcedActionThreshold = 4
	tddForcedThreshold    = 6
	executeOnlyThreshold  = 8
)

// hesitationKeywords maps words/phrases that signal second-guessing.
var hesitationKeywords = []string{
	"actually,",
	"wait,",
	"but what if",
	"on the other hand",
	"however,",
	"i'm not sure",
	"let me reconsider",
	"perhaps instead",
}

// proposingKeywords maps patterns that signal proposing-without-doing.
var proposingKeywords = []string{
	"option 1:",
	"option 2:",
	"option 3:",
	"alternative 1:",
	"alternative 2:",
	"approach a:",
	"approach b:",
}

// weightedTurn tracks hesitation signals for a single step in the sliding window.
type weightedTurn struct {
	weight   int
	signals  []HesitationSignal
	toolName string
	filePath string
}

// LoopDetector performs multi-signal hesitation analysis beyond the existing
// exact-repetition detection. It accumulates weighted signals over a sliding
// window and returns intervention levels when thresholds are breached.
type LoopDetector struct {
	windowSize      int
	window          []weightedTurn
	recentReads     []string // last N file paths read, for re-read detection
	maxReadsHistory int
}

// NewLoopDetector creates a detector with the given sliding window size.
func NewLoopDetector(windowSize int) *LoopDetector {
	return &LoopDetector{
		windowSize:      windowSize,
		window:          make([]weightedTurn, 0, windowSize),
		recentReads:     make([]string, 0, 10),
		maxReadsHistory: 10,
	}
}

// AnalyzeStep examines a completed agent step and returns the current
// intervention level based on accumulated hesitation signals.
//
// Parameters:
//   - content: the fantasy.ResponseContent from this step
//   - recentFilePath: the file path if this step read a file (empty otherwise)
//
// Returns the InterventionLevel and a list of detected signals for this step.
func (d *LoopDetector) AnalyzeStep(content fantasy.ResponseContent, recentFilePath string) (InterventionLevel, []HesitationSignal) {
	var signals []HesitationSignal
	var weight int
	toolCalls := content.ToolCalls()

	// Track recent reads for re-read detection
	if recentFilePath != "" {
		d.recentReads = append(d.recentReads, recentFilePath)
		if len(d.recentReads) > d.maxReadsHistory {
			d.recentReads = d.recentReads[len(d.recentReads)-d.maxReadsHistory:]
		}
	}

	// Signal 1: Thought without action (reasoning but 0 tool calls)
	if len(toolCalls) == 0 {
		sig := SignalThoughtWithoutAction
		signals = append(signals, sig)
		weight += hesitationsWeight[sig]
	}

	// Signal 2: Re-reading same file
	if recentFilePath != "" && d.isFileReRead(recentFilePath) {
		sig := SignalReReadingSameFile
		signals = append(signals, sig)
		weight += hesitationsWeight[sig]
	}

	// Signal 3: Second-guessing patterns in text content
	textContent := extractTextContent(content)
	if containsHesitationKeyword(textContent) {
		sig := SignalSecondGuessing
		signals = append(signals, sig)
		weight += hesitationsWeight[sig]
	}

	// Signal 4: Proposing without doing (lists options but no tool calls)
	if len(toolCalls) == 0 && containsProposingKeyword(textContent) {
		sig := SignalProposingWithoutDoing
		signals = append(signals, sig)
		weight += hesitationsWeight[sig]
	}

	// Determine primary tool name for tracking
	toolName := ""
	if len(toolCalls) > 0 {
		toolName = toolCalls[0].ToolName
	}

	// Add to sliding window
	turn := weightedTurn{
		weight:   weight,
		signals:  signals,
		toolName: toolName,
		filePath: recentFilePath,
	}
	d.window = append(d.window, turn)
	if len(d.window) > d.windowSize {
		d.window = d.window[len(d.window)-d.windowSize:]
	}

	return d.computeInterventionLevel(), signals
}

// ForcedMessage returns the message to inject for the given intervention level.
// Returns empty string for InterventionNone.
func ForcedMessage(level InterventionLevel) string {
	return forcedMessages[level]
}

// Reset clears the detector state, typically after an intervention is resolved.
func (d *LoopDetector) Reset() {
	d.window = d.window[:0]
	d.recentReads = d.recentReads[:0]
}

// WeightSum returns the total accumulated hesitation weight in the current window.
func (d *LoopDetector) WeightSum() int {
	total := 0
	for _, turn := range d.window {
		total += turn.weight
	}
	return total
}

func (d *LoopDetector) computeInterventionLevel() InterventionLevel {
	sum := d.WeightSum()
	switch {
	case sum >= executeOnlyThreshold:
		return InterventionExecuteOnly
	case sum >= tddForcedThreshold:
		return InterventionTDDForced
	case sum >= forcedActionThreshold:
		return InterventionForcedAction
	default:
		return InterventionNone
	}
}

func (d *LoopDetector) isFileReRead(path string) bool {
	if len(d.recentReads) < 2 {
		return false
	}
	// Check if this file was read in the last 3 reads (excluding the current one)
	lookback := d.recentReads[:len(d.recentReads)-1]
	start := len(lookback) - 3
	if start < 0 {
		start = 0
	}
	for _, p := range lookback[start:] {
		if p == path {
			return true
		}
	}
	return false
}

// extractTextContent extracts all text content from a ResponseContent.
func extractTextContent(content fantasy.ResponseContent) string {
	var sb strings.Builder
	for _, part := range content {
		if tc, ok := fantasy.AsContentType[fantasy.TextContent](part); ok {
			sb.WriteString(tc.Text)
			sb.WriteString(" ")
		}
	}
	return strings.ToLower(sb.String())
}

func containsHesitationKeyword(text string) bool {
	lower := strings.ToLower(text)
	for _, kw := range hesitationKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func containsProposingKeyword(text string) bool {
	lower := strings.ToLower(text)
	count := 0
	for _, kw := range proposingKeywords {
		if strings.Contains(lower, kw) {
			count++
		}
	}
	return count >= 2 // Need at least 2 options listed to qualify
}
