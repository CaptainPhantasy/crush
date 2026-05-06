# Gap Analysis Implementation Plan

Generated: 2026-04-22
Source: Floyd-Fork codebase audit vs OpenHands/Cline/upstream feature matrix
Methodology: mega-skills (pre-edit-intelligence → change-impact-analyzer → task-calibrator) + meta-cognitive-harness-dev

## Audit Results

### Items Already Present (NO ACTION REQUIRED)

| # | Item | Location | Evidence |
|---|------|----------|----------|
| 5 | Sub-agent delegation | `internal/agent/coordinator.go:983-999` | `runSubAgent()` — fully implemented with tests |
| 9 | Checkpoint/restore | `internal/wal/wal.go` + `internal/agent/tools/rollback.go` | WAL-based checkpoint + rollback tool registered |
| 13 | Plan/Act mode | `internal/agent/mode_selector.go` | ModeSelector with Explore→Plan→Execute→Verify→Done + budget enforcement |
| 14 | Task summarization | `internal/agent/agent.go:612` + server endpoint | Auto + manual session summarization |
| 15 | Code definitions | `internal/symbols/indexer.go` (497 lines) | Custom 4-language indexer with cross-file queries |

### Items Written in Floyd Main Only (PORT TO FORK)

| # | Item | Source (Floyd main) | Port Complexity |
|---|------|---------------------|-----------------|
| 4 | Context condensation | `internal/agent/agent.go:331-365` | Medium — extract into agent.go prepareMessages |
| 8 | Apply patch | `internal/agent/tools/apply_unified_diff.go` | Low — standalone tool, no internal deps |

### Items Missing From Both (NEW IMPLEMENTATION)

| # | Item | Priority | Rationale |
|---|------|----------|-----------|
| 1 | Browser automation | DEFER | Requires external binary (Playwright/CDP), not a Go builtin. MCP skill covers this. |
| 2 | IPython/Jupyter | DEFER | Requires Jupyter kernel runtime. Out of scope for a Go CLI tool. |
| 3 | Think tool | HIGH | Pure prompt engineering — zero-cost reasoning step. Immediate value. |
| 6 | Rule file management | MEDIUM | Agent needs to create/manage its own instruction files. |
| 7 | Skill invocation | LOW | Skills injected via system prompt currently. use_skill adds dynamic loading. |
| 10 | Worktree management | MEDIUM | Git worktree create/switch/merge — parallel dev without context switch. |
| 11 | jq builtin | HIGH | JSON is #1 structured data format agents encounter daily. |
| 12 | yq builtin | HIGH | YAML configs, CI/CD, k8s manifests — same category as jq. |
| 16 | tomlq builtin | MEDIUM | Cargo.toml, pyproject.toml — Rust/Python ecosystems. |
| 17 | CSV processing | LOW | Niche. Can defer to bash python one-liners. |

## Implementation Plan

### Phase 1: Port Existing (Floyd Main → Fork)

#### 1A. Context Condensation
- Source: `/Volumes/Storage/Floyd/internal/agent/agent.go:331-380`
- Target: `/Volumes/Storage/Floyd-Fork/internal/agent/agent.go` in `prepareMessages` equivalent
- Action: Port proactive context compaction logic (Phase 1 aggressive truncation of older tool outputs, Phase 2 standard truncation of recent outputs)
- Trigger: when estimated tokens > 85% of context window
- Files: `internal/agent/agent.go`

#### 1B. Apply Patch Tool
- Source: `/Volumes/Storage/Floyd/internal/agent/tools/apply_unified_diff.go`
- Target: `internal/agent/tools/apply_patch.go` + `apply_patch.md`
- Action: Port apply_patch tool that writes unified diff to temp file, invokes `patch -p1`
- Registration: Add to `coordinator.go` tool list + `allToolNames()` in config.go
- Files: `internal/agent/tools/apply_patch.go`, `internal/agent/tools/apply_patch.md`, `internal/agent/coordinator.go`, `internal/config/config.go`

### Phase 2: High-Priority New Tools

#### 2A. Think Tool
- New file: `internal/agent/tools/think.go` + `think.md`
- Mechanism: Returns empty response with metadata. Model uses it to "think out loud" without consuming action budget. The tool returns a confirmation that the thought was recorded.
- Uses `fantasy.NewParallelAgentTool` (no permission needed, no side effects)
- Registration: Add to coordinator.go + allToolNames()

#### 2B. jq Builtin (Structured Query)
- New file: `internal/agent/tools/jq.go` + `jq.md`
- Mechanism: Takes JSON input + jq expression, invokes system `jq` binary or falls back to embedded simple JSON path queries
- Parameters: `{ "input_file": "path/to/file.json", "expression": ".dependencies | keys", "raw_json": "..." }`
- Uses `fantasy.NewParallelAgentTool` (read-only, no permission needed for reads)
- Registration: Add to coordinator.go + allToolNames()

#### 2C. yq Builtin (YAML/JSON/TOML/XML Query)
- New file: `internal/agent/tools/yq.go` + `yq.md`
- Mechanism: Takes YAML/TOML/XML file + yq expression, invokes system `yq` binary
- Parameters: `{ "input_file": "path/to/file.yaml", "expression": ".services.web.ports", "format": "yaml" }`
- Format detection by file extension
- Registration: Add to coordinator.go + allToolNames()

### Phase 3: Medium-Priority New Tools

#### 3A. Worktree Management
- New file: `internal/agent/tools/worktree.go` + `worktree.md`
- Mechanism: Git worktree create/list/merge/remove
- Actions: `create` (branch + worktree), `list`, `remove`, `merge`
- Uses `fantasy.NewAgentTool` (requires permission — mutates filesystem)

#### 3B. Rule File Management
- New file: `internal/agent/tools/rule_file.go` + `rule_file.md`
- Mechanism: Create/edit/toggle agent instruction files (.cursorrules, .crushrules, CLINE.md style)
- Actions: `create`, `edit`, `toggle` (enable/disable), `list`
- Target: `.crushrules`, `.cursorrules`, `FLOYD.md` in project root
- Uses `fantasy.NewAgentTool` (requires permission — writes files)

#### 3C. tomlq Builtin
- Shares implementation with yq tool — yq already handles TOML via `yq` binary
- Merged into yq tool with format auto-detection

## File Manifest

New files:
```
internal/agent/tools/apply_patch.go
internal/agent/tools/apply_patch.md
internal/agent/tools/think.go
internal/agent/tools/think.md
internal/agent/tools/jq.go
internal/agent/tools/jq.md
internal/agent/tools/yq.go
internal/agent/tools/yq.md
internal/agent/tools/worktree.go
internal/agent/tools/worktree.md
internal/agent/tools/rule_file.go
internal/agent/tools/rule_file.md
```

Modified files:
```
internal/agent/agent.go          — context condensation port
internal/agent/coordinator.go    — tool registration
internal/config/config.go        — allToolNames() update
```

## Execution Order

1. Context condensation (agent.go modification)
2. Apply patch tool (standalone file + registration)
3. Think tool (standalone file + registration)
4. jq tool (standalone file + registration)
5. yq tool (standalone file + registration, handles tomlq too)
6. Worktree tool (standalone file + registration)
7. Rule file tool (standalone file + registration)
8. Config + coordinator registration sweep
9. Build verification
