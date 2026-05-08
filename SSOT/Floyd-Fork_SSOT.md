# Floyd-Fork SSOT (Single Source of Truth)
**Created:** 2026-04-26T21:22:04-0400
**Last Updated:** 2026-05-07T14:00:00-0400
**Governance:** .supercache/ v1.7.0

> **Compliance Notice:** This file must match the structure at
> `.supercache/templates/ssot-template.md`. This is the authoritative
> document for architecture and programmatic change facts of **Floyd-Fork**.

---

## Authority

This document is the **single source of truth** for architecture and
programmatic change facts of Floyd-Fork. All other documents must be treated
as **potentially flawed** unless their facts are confirmed here.

When a fact in any other document contradicts this SSOT, the SSOT wins. If the
SSOT itself is wrong, it is corrected via the **Verification Sweep Protocol**
below, not by editing other documents to match.

---

## Verification Sweep Protocol (required on every read)

When an agent reads this SSOT to perform a task:

1. Perform a **line-by-line verification review** of the sections relevant to
   the current task.
2. For each verified fact, append a verification entry to the **Verification
   Log** at the bottom of this file with:
   - Timestamp (`YYYY-MM-DD HH:MM TZ`)
   - Section/line reference
   - Evidence source (code path + line, command + output, build log, runtime
     behavior, etc.)
   - Confidence = 100%
3. If any fact cannot be verified to 100% confidence:
   - Mark it **UNVERIFIED** inline in the section where it appears
   - Add an entry to `Issues/Floyd-Fork_ISSUES.md` to track the discrepancy
   - Do NOT proceed on the assumption that the fact is true

### Positive Reinforcement (required)

For each fact verified at 100% confidence during a sweep, emit the
acknowledgement:

```
Verified as fact (100%): <fact summary>
```

This pattern is deliberate — it reinforces evidence-first thinking and makes
the verification record auditable after the fact.

---

## Current State

**Phase:** Active development (post-upstream-merge stabilization)
**Status:** Active
**Last Agent Session:** 2026-05-07T14:00:00-0400

---

## Architecture Facts

- Module path is `github.com/charmbracelet/crush` (upstream path retained;
  fork identity is via `appName="floyd"` in `internal/config/config.go:25`,
  not module rename).
- CLI entry via `main.go` → `internal/cmd` (cobra commands). Top-level wiring
  in `internal/app/app.go`.
- Agent conversations run in `internal/agent/agent.go` (SessionAgent).
  Coordinator manages named agents ("coder", "task") via
  `internal/agent/coordinator.go`.
- System prompts are Go templates in `internal/agent/templates/*.md.tpl` with
  runtime data injection.
- All built-in tools live in `internal/agent/tools/` with `.go` implementation
  and `.md` description files.
- MCP client integration via `internal/agent/tools/mcp/`.
- Persistence: SQLite via sqlc. SQL queries in `internal/db/sql/`, generated
  Go code in `internal/db/`. Migrations in `internal/db/migrations/`.
- TUI: Bubble Tea v2 (`charm.land/bubbletea/v2`) in `internal/ui/`.
- LSP client manager in `internal/lsp/` with auto-discovery and on-demand
  startup.
- Context files: reads AGENTS.md, CRUSH.md, CLAUDE.md, GEMINI.md (and
  `.local` variants) from working directory.
- Builds with `CGO_ENABLED=0` and `GOEXPERIMENT=greenteagc` for static
  binary with Green Tea GC.

### Fork-specific additions (20 features)

- Anti-paralysis engine: `internal/agent/loop_detection_enhanced.go`,
  `progress_monitor.go`, `mode_selector.go`, `tdd_forcer.go`.
- Runtime agent loader: `internal/agents/loader.go` plus 4 agent definition
  files.
- Extended tools: `batch.go`, `verify_edit.go`, `rollback.go`, `symbols.go`,
  `handoff.go` in `internal/agent/tools/`.
- ContentCache wiring in `write.go` and `edit.go`.
- Noise-aware grep deprioritization: `noiseScore()` in `grep.go`.
- Bridge protocol: `internal/bridge/bridge.go`.
- Profile system: 8 YAML files in `profiles/`.
- Dialog UI additions: `agent_library.go`, `skills_library.go`,
  `plugins_library.go`, `commands_item.go`, `mcp.go`, `config_audit.go` in
  `internal/ui/dialog/`.

### Stack

- **Primary language**: Go 1.26 (go.mod: `go 1.26.2`)
- **Framework**: Bubble Tea v2 (TUI), Fantasy (LLM abstraction), Glamour v2
  (markdown rendering)
- **Runtime**: Go binary (CGO_ENABLED=0, GOEXPERIMENT=greenteagc)
- **Module system**: Go modules

### Key architectural choices

- **Config is a Service**: accessed via `config.Service`, not global state.
- **Tools are self-documenting**: each tool has a `.go` implementation and a
  `.md` description file.
- **Pub/sub for decoupling**: `internal/pubsub` for cross-component
  communication between agent, UI, and services.
- **Git merge (not rebase) for upstream sync**: preserves fork commit history
  and enables clean future merges.

---

## Key Decisions

| Date | Decision | Rationale | Decided By |
|---|---|---|---|
| 2026-04-26 | Fork Crush as Floyd-Fork with identity rename | Custom agent tooling, anti-paralysis engine, extended tool set | Douglas Talley |
| 2026-04-26 | Binary keeps name `crush`, only config identity forked | Minimal diff from upstream; easier future merges | Douglas Talley |
| 2026-05-07 | Merge upstream v0.59→v0.66 via git merge | Preserve fork commits; three-way merge resolved correctly | Douglas Talley |
| 2026-05-07 | Accept glm-5.1 test failure as known issue | Requires external Hyper API credentials; pre-existing, not merge-introduced | Douglas Talley |
| 2026-05-07 | Governance reconciliation to v1.7.0 | Project pin was 1.6.2, docs at 1.5.0; canonical is 1.7.0 | Douglas Talley |

---

## Dependencies

| Dependency | Version | Purpose | Criticality |
|---|---|---|---|
| charm.land/fantasy | (go.mod) | LLM provider abstraction (Anthropic, OpenAI, Gemini, etc.) | critical |
| charm.land/bubbletea/v2 | (go.mod) | TUI framework | critical |
| charm.land/lipgloss/v2 | (go.mod) | Terminal styling | critical |
| charm.land/glamour/v2 | (go.mod) | Markdown rendering | critical |
| charm.land/catwalk | (go.mod) | Snapshot/golden-file testing | supporting |
| sqlc | (build-time) | SQL→Go code generation | critical |

---

## Deployment

This project is a CLI tool. No service deployment. Users build and run locally.

| Environment | URL / Location | Status | Last Deploy |
|---|---|---|---|
| local | Binary on developer machine | dev | N/A |
| origin | github.com/CaptainPhantasy/crush | live | 2026-05-07 |
| upstream | github.com/charmbracelet/crush | upstream source | N/A |

---

## Known Patterns & Lessons

| Pattern | Trigger | Fix | Confidence |
|---|---|---|---|
| style-hallucination | After upstream merge touching `internal/ui/styles/` | Map hallucinated fields to actual `Styles` struct fields | 1.0 |
| config-filename-mismatch | Test fails looking for `crush.json` | Rename to `floyd.json` in test files | 1.0 |
| premature-return | Commands not appearing in command palette | Check for early returns before command registration | 1.0 |

---

## Verification Log (append-only)

Every sweep of this SSOT must append one or more entries here. Never edit or
remove existing entries.

| Timestamp | Section / Line | Fact Verified | Evidence Source | Confidence |
|---|---|---|---|---|
| 2026-04-26T21:22:04-0400 | Authority | Document initialized as SSOT | bootstrap.sh --init created from template | 100% |
| 2026-05-07T14:00:00-0400 | Stack, Architecture Facts, Fork-specific additions, Key Decisions, Dependencies, Deployment | All sections reconciled with actual codebase state after upstream merge v0.59→v0.66 | go.mod, internal/config/config.go:25, git log --oneline -30, directory listing | 100% |

---

## Change Log (append-only)

- 2026-04-26T21:22:04-0400 — Initialized SSOT.
- 2026-05-07T14:00:00-0400 — Reconciled SSOT to governance v1.7.0 after
  upstream merge. Filled all placeholder sections with verified project facts:
  Go 1.26, Bubble Tea v2, SQLite via sqlc, CLI (no port), 20 fork features,
  merge decision log, dependency inventory, deployment model.

<!-- Append new entries BELOW this comment line, in chronological order. -->
<!-- Never edit or remove existing entries — this is the authoritative change history. -->

---

## Mandatory execution contract
For EACH requested item:
1) Show exact action taken
2) Show direct evidence (file/line/command/output)
3) Show verification result
4) Mark status only after proof

## Forbidden behaviors
- Declaring "done" without evidence
- Collapsing multiple requested items into one vague summary
- Skipping failed steps without explicit blocker report

## Required output structure
A) Requested items checklist
B) Per-item evidence ledger
C) Verification receipts
D) Completeness matrix (item -> done/blocked -> evidence)

## Hard gate
If any requested item has no evidence row, final status MUST be INCOMPLETE.
