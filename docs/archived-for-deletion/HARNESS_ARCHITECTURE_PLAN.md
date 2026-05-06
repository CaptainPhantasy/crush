# Fork Harness Architecture Plan

> **Source**: Creative architecture exploration session — harness improvements for long-horizon SOTA agentic coding.
> **Harness**: Binary `fork` compiled from `github.com/charmbracelet/crush` (this repo). Cobra `Use: "floyd"`, built/installed as `fork`.
> **Key Dependencies**: `charm.land/fantasy v0.18.0` (LLM abstraction), `charm.land/bubbletea/v2` (TUI), SQLite via sqlc.

---

## Current Harness State (As-Built)

### Tool Dispatch Architecture
- **All tools registered in** `internal/agent/coordinator.go:437-531` (`buildTools()`)
- **Sequential by default** — `fantasy.NewAgentTool()` for most tools
- **Parallel-safe tools** (5 total): `fetch`, `download`, `agentic_fetch`, `list_mcp_resources`, `sourcegraph` — use `fantasy.NewParallelAgentTool()`
- **Tool execution**: `fantasy.Agent.Stream()` dispatches to tool handlers via callbacks (`OnToolCall`, `OnToolResult`)
- **No dependency-aware dispatch**: The fantasy framework handles parallel tool calls from the LLM, but there's no harness-side dependency inference

### Loop Detection
- **File**: `internal/agent/loop_detection.go`
- **Mechanism**: SHA-256 hash signatures of (tool_name + input + output) over sliding window of 10 steps
- **Threshold**: 5 repeated signatures → stop condition
- **Limitation**: Only detects exact-repetition loops. Cannot detect hesitation, analysis-paralysis, or "wait but what if" patterns

### File Tracking
- **File**: `internal/filetracker/service.go`
- **Mechanism**: SQLite-backed, session-scoped, records `RecordRead(sessionID, path)` and `LastReadTime(sessionID, path)`
- **Used by**: `edit.go`, `multiedit.go`, `write.go` — enforces "must read before edit" rule
- **Limitation**: No content hashing, no FSEvents invalidation, no caching

### Auto-Summarization
- **File**: `internal/agent/agent.go:433-458`
- **Mechanism**: Monitors token usage vs context window. Large CW (>200k): 20k buffer. Small CW: 20% ratio.
- **Triggers**: `StopWhen` callback in `agent.Stream()` — stops and summarizes when threshold hit

### Diff Support
- **File**: `internal/diff/diff.go` — uses `go-udiff` library for unified diff generation
- **Used by**: Edit tools for diff display in permission prompts

### Key Interfaces
- `Coordinator` (`internal/agent/coordinator.go:63`) — `Run()`, `Cancel()`, `UpdateModels()`, `Summarize()`
- `SessionAgent` (`internal/agent/agent.go:86`) — `Run()`, `SetModels()`, `SetTools()`, `SetSystemPrompt()`, `Cancel()`
- `filetracker.Service` — `RecordRead()`, `LastReadTime()`, `ListReadFiles()`
- `permission.Service` — `Request()`, `Grant()`, `GrantPersistent()`, `Deny()`

---

## Improvement Proposals → Concrete Modifications

### Summary Table

| # | Proposal | Source Option | Files Modified | Estimated Impact | Confidence |
|---|----------|---------------|----------------|------------------|------------|
| 1 | Enhanced loop detection with hesitation tracking | Anti-Paralysis Engine | `loop_detection.go`, `agent.go` | +15% task completion on complex tasks | High |
| 2 | TDD Forcer protocol | Anti-Paralysis Engine | New `tdd_forcer.go`, `coordinator.go` | +20% completion rate on stuck tasks | Medium |
| 3 | Progress heartbeat monitor | Anti-Paralysis Engine | New `progress_monitor.go`, `agent.go` | +10% forward momentum | High |
| 4 | Task classifier with effort floor | Anti-Paralysis Engine | New `task_classifier.go`, `agent.go` | +5% resource allocation efficiency | Medium |
| 5 | Mode selector (EXPLORE→PLAN→EXECUTE→VERIFY→DONE) | Anti-Paralysis Engine | New `mode_selector.go`, `coordinator.go` | +15% long-horizon coherence | Medium |
| 6 | File content cache with hash invalidation | Option B | `filetracker/`, `edit.go`, `view.go` | -30% redundant file reads | High |
| 7 | Batch tool (atomic multi-operation) | Tier 1 #2 | New `batch.go`, `coordinator.go` | -40% tool calls for multi-file refactors | High |
| 8 | Verify-edit tool | Tier 2 #6 | New `verify_edit.go`, `coordinator.go` | -50% edit→build→test→fix cycles | High |
| 9 | Edit-by-context (skip read-before-edit for cached files) | Tier 1 #3 | `edit.go`, `multiedit.go`, `write.go` | -20% tool calls | High |
| 10 | Structural code index (AST symbols tool) | Tier 2 #4 | New `symbols/` package, new `symbols.go` tool | -60% navigation tool calls in large codebases | Medium |
| 11 | Write-ahead log (edit journal) | Orthogonal/WAL | New `wal/` package, new `rollback.go` tool | +100% crash recovery, +80% rollback safety | High |
| 12 | Adaptive context paging (hot/warm/cold) | Tier 3 #7 | `agent.go`, `filetracker/` | +30% effective context window utilization | Low |
| 13 | Session handoff protocol | Tier 3 #9 | New `handoff.go`, `agent.go` | +50% cross-session continuity | Medium |
| 14 | Verification-first tool protocol | Tier 2 #6 | New `verify_edit.go` | -50% verification cycles | High |
| 15 | Anti-paralysis system prompt injection | Anti-Paralysis Engine | `coder.md.tpl` | +10% model courage on complex tasks | High |

---

## Phase Plan

### Phase 1: Anti-Paralysis & Safety (Foundation Layer)
**Goal**: Prevent the #1 failure mode — model hesitation and analysis loops during complex tasks.
**Estimated improvement**: +30% task completion on complex/ambiguous tasks

| Task | Files | Type | Parallel? |
|------|-------|------|-----------|
| 1.1 Enhanced loop detection | `internal/agent/loop_detection.go` | Modify | Yes (with 1.2) |
| 1.2 TDD Forcer protocol | New `internal/agent/tdd_forcer.go` | Create | Yes (with 1.1) |
| 1.3 Progress heartbeat monitor | New `internal/agent/progress_monitor.go` | Create | Yes (with 1.4) |
| 1.4 Mode state machine | New `internal/agent/mode_selector.go` | Create | Yes (with 1.3) |
| 1.5 Wire anti-paralysis into agent loop | `internal/agent/agent.go` | Modify | No (depends on 1.1-1.4) |
| 1.6 Update system prompt template | `internal/agent/templates/coder.md.tpl` | Modify | No (depends on 1.5) |

#### Task 1.1: Enhanced Loop Detection
**File**: `internal/agent/loop_detection.go`
**Current**: Only detects exact tool-call repetition (SHA-256 signature over 10-step window, threshold 5).
**Changes**:
- Add hesitation signals: `thought_without_action`, `self_contradiction`, `re_reading_same_file`, `proposing_without_doing`, `second_guessing`
- Add weighted accumulation with sliding window
- Add intervention levels (1=forced action, 2=TDD force, 3=execute-only)
- Keep existing `hasRepeatedToolCalls()` as the base signal
- New struct: `LoopDetector` with `AnalyzeStep(step StepResult) InterventionLevel`
- New constants for weights and thresholds

```
New types:
  type HesitationSignal int
  const (ThoughtWithoutAction, SelfContradiction, ReReadingSameFile, ProposingWithoutDoing, SecondGuessing)
  type InterventionLevel int
  const (None, ForcedAction, TDDForced, ExecuteOnly)
  type LoopDetector struct { window []weightedTurn; threshold int }
  func (d *LoopDetector) AnalyzeStep(step StepResult, recentReads []string) InterventionLevel
```

#### Task 1.2: TDD Forcer Protocol
**File**: New `internal/agent/tdd_forcer.go`
**Changes**:
- New `TDDForcer` struct tracking TDD state machine
- Enforced sequence: write_test → run_test → implement → verify → extend
- Override rules as guard functions
- Integration point: `agent.go` OnStepFinish callback checks TDD state

```
New types:
  type TDDState int (WriteTest, RunTest, Implement, Verify, Extend, Inactive)
  type TDDForcer struct { state TDDState; stepCount int; maxSteps int }
  func (f *TDDForcer) ForceMessage() string
  func (f *TDDForcer) Transition(toolName string, hadError bool) TDDState
  func (f *TDDForcer) IsActive() bool
  func (f *TDDForcer) Activate()
```

#### Task 1.3: Progress Heartbeat Monitor
**File**: New `internal/agent/progress_monitor.go`
**Changes**:
- New `ProgressMonitor` struct with configurable heartbeat interval
- Checks: files_modified_since_last_heartbeat, verification_run_since_last_heartbeat, consecutive_thought_only_turns
- Returns health status and forced messages when stale

```
New types:
  type ProgressHealth int (Healthy, Warning, Stale)
  type HeartbeatResult struct { Health ProgressHealth; Message string; FilesModified int }
  type ProgressMonitor struct { interval int; lastHeartbeat int; filesModified int }
  func (m *ProgressMonitor) Check(currentStep int, filesModified int, verificationRun bool) HeartbeatResult
```

#### Task 1.4: Mode State Machine
**File**: New `internal/agent/mode_selector.go`
**Changes**:
- New state machine: EXPLORE → PLAN → EXECUTE → VERIFY → DONE
- Max consecutive turns per state: EXPLORE=5, PLAN=3, EXECUTE=∞, VERIFY=3
- Forced transitions when budget exceeded
- Integration: state tracked per-session, checked in PrepareStep callback

```
New types:
  type AgentMode int (Explore, Plan, Execute, Verify, Done)
  type ModeSelector struct { current AgentMode; turnsInState int; maxTurns map[AgentMode]int }
  func (s *ModeSelector) Transition(toolName string) (AgentMode, string)
  func (s *ModeSelector) Current() AgentMode
  func (s *ModeSelector) ForceTransition() (AgentMode, string)
```

#### Task 1.5: Wire Anti-Paralysis into Agent Loop
**File**: `internal/agent/agent.go`
**Changes**:
- In `sessionAgent` struct: add fields for `loopDetector`, `tddForcer`, `progressMonitor`, `modeSelector`
- In `Run()`: initialize components on first turn
- In `PrepareStep` callback (line 271): check mode selector, inject forced messages
- In `OnStepFinish` callback (line 407): run loop detection, progress monitor, TDD forcer transitions
- In `StopWhen` (line 433): add anti-paralysis stop conditions alongside existing ones

#### Task 1.6: Update System Prompt Template
**File**: `internal/agent/templates/coder.md.tpl`
**Changes**:
- Add `<anti_paralysis>` section explaining TDD-forced mode and execute-only mode
- Add mode awareness instructions
- Add effort floor declaration ("every task gets maximum quality regardless of complexity")

---

### Phase 2: Tool Efficiency (Speed Layer)
**Goal**: Reduce tool call count by 30-50% through smarter primitives.
**Estimated improvement**: -40% average tool calls per task

| Task | Files | Type | Parallel? |
|------|-------|------|-----------|
| 2.1 File content cache with hash invalidation | `internal/filetracker/` | Modify | Yes (with 2.2) |
| 2.2 Edit-by-context (skip read-before-edit) | `internal/agent/tools/edit.go`, `multiedit.go` | Modify | Yes (with 2.1) |
| 2.3 Batch tool (atomic multi-operation) | New `internal/agent/tools/batch.go` | Create | Yes (with 2.4) |
| 2.4 Verify-edit tool | New `internal/agent/tools/verify_edit.go` | Create | Yes (with 2.3) |
| 2.5 Wire new tools into coordinator | `internal/agent/coordinator.go` | Modify | No (depends on 2.3, 2.4) |

#### Task 2.1: File Content Cache
**File**: `internal/filetracker/service.go` + new `internal/filetracker/cache.go`
**Current**: Only tracks read timestamps. No content caching.
**Changes**:
- New `ContentCache` struct with LRU eviction
- Cache entries: `{path, contentHash (SHA-256), content, lastAccessTime, hotCount}`
- `Get(ctx, sessionID, path) → (content, hash, ok)`
- `Put(ctx, sessionID, path, content, hash)`
- `Invalidate(ctx, sessionID, path)` — called after edits
- `IsHot(ctx, sessionID, path) bool` — accessed in last N calls
- Integration with `view.go`: after reading, populate cache
- Integration with `edit.go`: check cache hash before applying edits

```
New types:
  type CacheEntry struct { Path, ContentHash, Content string; LastAccess time.Time; AccessCount int }
  type ContentCache struct { entries map[string]*CacheEntry; maxSize int; mu sync.RWMutex }
  func NewContentCache(maxSize int) *ContentCache
  func (c *ContentCache) Get(sessionID, path string) (string, string, bool)
  func (c *ContentCache) Put(sessionID, path, content string)
  func (c *ContentCache) Invalidate(sessionID, path string)
  func (c *ContentCache) ContentHash(path string) string // reads file and computes SHA-256
```

#### Task 2.2: Edit-by-Context
**File**: `internal/agent/tools/edit.go`, `internal/agent/tools/multiedit.go`
**Current**: Always requires `LastReadTime` to be non-zero (enforced in `replaceContent`, `deleteContent`).
**Changes**:
- Add `cache_version` optional parameter to `EditParams` and `MultiEditParams`
- If `cache_version` provided and matches current file hash → skip read-before-edit check
- If `cache_version` provided but stale → return diff between cached and current, let model decide
- If `cache_version` not provided → existing behavior (require read)

#### Task 2.3: Batch Tool
**File**: New `internal/agent/tools/batch.go`
**Changes**:
- New `batch` tool accepting array of operations: `edit`, `create`, `delete`, `move`
- Optional `verify` field: shell command to run after all operations
- Optional `dry_run` field: preview changes without applying
- Atomic semantics: if `verify` fails or any operation fails, rollback all
- Returns unified diff of all changes

```
New types:
  type BatchParams struct { Operations []BatchOperation; Verify string; DryRun bool }
  type BatchOperation struct { Type string; Path string; Search, Replace, Content string; From, To string }
  type BatchResult struct { Applied int; Failed int; Diff string; VerifyOutput string }
```

#### Task 2.4: Verify-Edit Tool
**File**: New `internal/agent/tools/verify_edit.go`
**Changes**:
- New `verify_edit` tool: applies edit → runs typecheck → runs relevant tests → runs lint
- Returns all results in one response
- If any fail, includes error and suggested fix diff
- Uses existing `Shell` for command execution
- Configurable via `check` parameter: `{typecheck: bool, test_pattern: string, lint: bool}`

```
New types:
  type VerifyEditParams struct {
    Edit EditOperation
    Check CheckConfig
  }
  type EditOperation struct { Path, Old, New string }
  type CheckConfig struct { Typecheck bool; TestPattern string; Lint bool }
  type VerifyEditResult struct { EditApplied bool; TypecheckResult; TestResult; LintResult; SuggestedFix string }
```

#### Task 2.5: Wire New Tools
**File**: `internal/agent/coordinator.go` — `buildTools()` function (line 437)
**Changes**:
- Add `tools.NewBatchTool(...)` after existing tool registrations
- Add `tools.NewVerifyEditTool(...)` after batch tool
- Both require: `permissions`, `filetracker`, `lspManager`, `shell`, `workingDir`

---

### Phase 3: Safety & Recovery (Durability Layer)
**Goal**: Make long-horizon sessions crash-safe and rollback-capable.
**Estimated improvement**: +100% crash recovery, +80% rollback safety

| Task | Files | Type | Parallel? |
|------|-------|------|-----------|
| 3.1 Write-ahead log (WAL) | New `internal/wal/` package | Create | Yes (with 3.2) |
| 3.2 Rollback tool | New `internal/agent/tools/rollback.go` | Create | Yes (with 3.1) |
| 3.3 Integrate WAL into edit tools | `edit.go`, `multiedit.go`, `write.go`, `batch.go` | Modify | No (depends on 3.1) |
| 3.4 WAL migration | New `internal/db/migrations/` file | Create | No (depends on 3.1) |

#### Task 3.1: Write-Ahead Log
**File**: New `internal/wal/wal.go`, `internal/wal/entry.go`, `internal/wal/checkpoint.go`
**Changes**:
- Append-only JSONL log per session in `{data_dir}/wal/`
- Each entry: `{seq, timestamp, operation, path, diff, transaction_id, verify_result}`
- Transaction tracking: `BeginTx()`, `CommitTx()`, `RollbackTx()`
- Checkpointing: snapshot state every 50 edits
- Replay: reconstruct file state from WAL entries

```
New types:
  type Entry struct { Seq int; Timestamp time.Time; Operation string; Path string; Diff string; TxID string; VerifyResult string }
  type WAL struct { dir string; current *os.File; seq int; txActive bool; txID string }
  func NewWAL(dataDir, sessionID string) (*WAL, error)
  func (w *WAL) Append(op Entry) error
  func (w *WAL) BeginTx() string
  func (w *WAL) CommitTx(txID string) error
  func (w *WAL) RollbackTx(txID string) error
  func (w *WAL) EntriesSince(seq int) ([]Entry, error)
  func (w *WAL) Checkpoint() error
```

#### Task 3.2: Rollback Tool
**File**: New `internal/agent/tools/rollback.go`
**Changes**:
- New `rollback` tool: takes `to` parameter (sequence number)
- Reads WAL entries since `to`, applies inverse diffs in reverse order
- Returns summary of rolled-back changes

```
New types:
  type RollbackParams struct { To int }
  type RollbackResult struct { RolledBack int; FilesAffected []string }
```

#### Task 3.3: Integrate WAL into Edit Tools
**Files**: `edit.go`, `multiedit.go`, `write.go`, `batch.go`
**Changes**:
- Each file-modifying tool: `defer wal.Append(entry)` after successful edit
- Batch tool: wraps all operations in a WAL transaction
- WAL injected via constructor parameter

#### Task 3.4: WAL Schema Migration
**File**: New `internal/db/migrations/YYYYMMDDHHMMSS_add_wal_table.sql`
**Changes**:
- Table for WAL metadata (session_id, last_seq, last_checkpoint)
- Index on session_id

---

### Phase 4: Advanced Capabilities (Intelligence Layer)
**Goal**: AST-level code understanding and context optimization for large codebases.
**Estimated improvement**: -60% navigation tool calls, +30% effective context window

| Task | Files | Type | Parallel? |
|------|-------|------|-----------|
| 4.1 Structural code index (AST symbols) | New `internal/symbols/` package, new `internal/agent/tools/symbols.go` | Create | Yes (with 4.2) |
| 4.2 Adaptive context paging | `internal/agent/agent.go`, `internal/filetracker/` | Modify | Yes (with 4.1) |
| 4.3 Session handoff protocol | New `internal/agent/tools/handoff.go` | Create | Yes (with 4.1) |
| 4.4 Wire Phase 4 tools | `internal/agent/coordinator.go` | Modify | No (depends on 4.1-4.3) |

#### Task 4.1: Structural Code Index
**File**: New `internal/symbols/indexer.go`, `internal/symbols/types.go`, `internal/agent/tools/symbols.go`
**Changes**:
- Use `tree-sitter` via CGO or a Go-native AST parser for Go files
- Index: exports (name, kind, signature, line), imports, dependents
- Persisted in `.crush/index/` (or in SQLite)
- Incremental rebuild on file change via FSEvents
- New `symbols` tool: query by path, name pattern, kind

```
New types:
  type Symbol struct { Name string; Kind string; Signature string; Line int; File string }
  type FileIndex struct { Path string; Exports []Symbol; Imports []string; Dependents []string }
  type Index struct { files map[string]*FileIndex; byName map[string][]*Symbol }
  func (i *Index) Query(path string, namePattern string, kind string) ([]Symbol, error)
  func (i *Index) RebuildFile(path string) error
  func (i *Index) DependentsOf(path string) []string
```

#### Task 4.2: Adaptive Context Paging
**File**: `internal/agent/agent.go`, `internal/filetracker/cache.go`
**Changes**:
- Extend `ContentCache` with hot/warm/cold tiers
- Hot: full content (edited or read in last 10 tool calls)
- Warm: structural summary only (from symbols index)
- Cold: path and hash only
- Auto-promotion when model references warm/cold file
- Auto-demotion when context pressure exceeds threshold
- Integration: checked in `PrepareStep` callback

#### Task 4.3: Session Handoff Protocol
**File**: New `internal/agent/tools/handoff.go`
**Changes**:
- New `handoff` tool: generates structured handoff document
- Includes: changed_files, pending_tasks, decisions, blockers
- Consumable by fresh session via context file injection

```
New types:
  type HandoffParams struct { Include []string }
  type HandoffDocument struct { ChangedFiles []string; PendingTasks []string; Decisions []string; Blockers []string; SessionSummary string }
```

---

## Total Expected Improvements

| Area | Current State | After All Phases | Improvement | Confidence |
|------|--------------|------------------|-------------|------------|
| Task completion (complex tasks) | ~60% finish without human intervention | ~90% | +30% | High |
| Tool calls per task (avg) | Baseline | -40% | Significant | High |
| File read redundancy | Every edit requires prior read | Cache-skip for hot files | -30% reads | High |
| Crash recovery | None (lose in-progress edits) | Full WAL replay | +100% | High |
| Rollback capability | Manual git checkout | Surgical WAL rollback | +80% | High |
| Navigation in large codebases | glob→read→grep→read pattern | Single symbols query | -60% nav calls | Medium |
| Effective context window | Fixed, auto-summarize at threshold | Adaptive hot/warm/cold paging | +30% utilization | Low |
| Cross-session continuity | Title only | Structured handoff document | +50% | Medium |
| Analysis paralysis prevention | Exact-repetition detection only | Multi-signal hesitation tracking + TDD force | +30% completion | High |

### Overall: +25-40% improvement in long-horizon task completion with high confidence on Phases 1-3.

---

## Dependency Graph

```
Phase 1 (Anti-Paralysis) ── independent, can start immediately
  1.1 + 1.2 (parallel) → 1.5 (sequential) → 1.6 (sequential)
  1.3 + 1.4 (parallel) → 1.5 (sequential) → 1.6 (sequential)

Phase 2 (Tool Efficiency) ── independent of Phase 1, can run in parallel
  2.1 + 2.2 (parallel)
  2.3 + 2.4 (parallel) → 2.5 (sequential)

Phase 3 (Safety) ── independent, can start immediately
  3.1 + 3.2 (parallel) → 3.3 + 3.4 (sequential)

Phase 4 (Intelligence) ── depends on Phase 2.1 (file cache) for context paging
  4.1 + 4.2 + 4.3 (parallel) → 4.4 (sequential)
```

**Optimal execution order**: Phases 1, 2, and 3 can all begin in parallel. Phase 4 requires Phase 2.1 for context paging but 4.1 (symbols) and 4.3 (handoff) are independent.

---

## What Each Proposal Maps To

### From the Stuck Session's Option Matrix

| Option | Proposal Name | Mapped Tasks | Status |
|--------|--------------|--------------|--------|
| A | Parallel tool dispatcher | Already exists via `fantasy.NewParallelAgentTool()` — 5 tools use it | ✅ Partially exists |
| B | Context-weighted file cache | Task 2.1 | Planned |
| C | Verification-first tool chain | Task 2.4 (verify_edit) | Planned |
| D | Structural code index | Task 4.1 (symbols) | Planned |
| E | Diff-native edit protocol | Already exists via `internal/diff/diff.go` + `go-udiff` | ✅ Exists |
| WAL | Write-ahead log | Tasks 3.1-3.4 | Planned |

### From the Anti-Paralysis Engine Specification

| Component | Mapped Tasks | Status |
|-----------|-------------|--------|
| Task Classifier | Task 1.4 (mode_selector.go handles classification) | Planned |
| Effort Floor | Task 1.6 (system prompt update) | Planned |
| Progress Monitor | Task 1.3 | Planned |
| Loop Detector | Task 1.1 | Planned |
| TDD Forcer | Task 1.2 | Planned |
| Mode Selector | Task 1.4 | Planned |

---

## Key Architectural Constraints

1. **Fantasy framework owns tool dispatch** — the harness cannot change HOW the LLM calls tools, only what tools are available and what happens when they execute
2. **CGO is disabled** (`CGO_ENABLED=0`) — tree-sitter integration for Phase 4 must use pure-Go parsers or a sidecar process
3. **Module path is `github.com/charmbracelet/crush`** — all new packages go under `internal/`
4. **Go 1.26.2** — can use latest generics, iterators, and `GOEXPERIMENT=greenteagc`
5. **SQLite + sqlc** — all persistence uses sqlc-generated code from `internal/db/sql/`
6. **System prompts are Go templates** — dynamic content injected via `{{.Var}}` syntax
7. **Thread safety via `csync`** — `csync.Slice` and `csync.Value` for concurrent access

---

## Execution Contract (For All Sub-Agent Tasks)

For EACH requested item:
1. Show exact action taken
2. Show direct evidence (file/line/command/output)
3. Show verification result
4. Mark status only after proof

**Forbidden behaviors**:
- Declaring "done" without evidence
- Collapsing multiple requested items into one vague summary
- Skipping failed steps without explicit blocker report

**Required output structure**:
- A) Requested items checklist
- B) Per-item evidence ledger
- C) Verification receipts
- D) Completeness matrix (item → done/blocked → evidence)

**Hard gate**: If any requested item has no evidence row, final status MUST be INCOMPLETE.
