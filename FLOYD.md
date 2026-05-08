# Floyd-Fork — FLOYD.md
**Version:** 1.7.0
**Initialized:** 2026-04-26T21:22:04-0400
**Governance:** .supercache/ v1.7.0
**Port:** N/A — CLI tool, no port binding
**Drive:** /Volumes/Storage
**Path:** /Volumes/Storage/Floyd-Fork

> **Compliance Notice:** This file must match the template at
> `.supercache/templates/floyd-md-template.md`. If you are an agent reading
> this file and it is missing sections from the template, edit this file to
> add them. Preserve all project-specific content below. The template is the
> spec. This file is the implementation. Make them match.

---

## Agent Contract

You are working on **Floyd-Fork**, a Legacy AI project.

**This file (`FLOYD.md`) is the canonical project spec.** It is authoritative
for project identity, stack, ports, build commands, environment variables, and
project-specific rules. All agents — Floyd, Claude, or any model routed through
the OhMyFloyd harness — read this file first.

**Some projects also have a `CLAUDE.md` adapter** alongside this file. That
adapter is optional and applies only when Claude is the active agent. It does
not duplicate anything here; it layers Claude-specific behavior and role
guidance on top. If `CLAUDE.md` conflicts with `FLOYD.md` on project facts,
`FLOYD.md` wins. See `.supercache/templates/claude-md-template.md` for the
adapter spec.

### Before You Start
1. Read this file completely. Do not skim. Every section constrains your
   behavior.
2. **If you are Claude Code**: also read `CLAUDE.md` if it exists at the
   project root. It contains your role, division of labor with Floyd, and
   Claude-specific rules.
3. Read `.supercache/READONLY` — you MUST NOT write to `.supercache/`.
4. Read `SSOT/Floyd-Fork_SSOT.md` for current project state. Perform the
   Verification Sweep Protocol defined in
   `.supercache/contracts/document-management.md` for sections relevant to
   your task.
5. Read `Issues/Floyd-Fork_ISSUES.md` for open issues and blockers.
6. This project is a **CLI tool — no port binding**. Port allocation policy
   does not apply. Skip port-related steps.
7. Read `.supercache/contracts/execution-contract.md` — this governs how you
   prove your work.
8. Read `.supercache/contracts/repo-structure.md` — canonical layout for this
   project's language, plus the migration workflow if structural changes are
   needed.
9. Read `.supercache/contracts/git-discipline.md` — pre-commit checklist,
   commit message standards, secret hygiene, and reputation guardrails.
10. Read `.supercache/contracts/document-management.md` — Anti-Cruft Rule,
    canonical document homes, SSOT verification sweep, reference materials
    tier.
11. Read `.supercache/contracts/repo-hygiene.md` — `.gitignore` baseline for
    this language, cleanup triggers, project root tidiness standards.
12. Read `.supercache/manifests/model-routing.yaml` — this tells you which LLM
    to use for what.

### Governance Location
```
.supercache/ → /Volumes/SanDisk1Tb/.supercache
```
This directory contains global templates, contracts, manifests, and routing
config. It is **READ-ONLY**. Do not create, modify, or delete any file there.

### Where You Write

| Location             | Purpose                                          | Example                                         |
|----------------------|--------------------------------------------------|-------------------------------------------------|
| `SSOT/`              | Project status, decisions, findings, verification | `SSOT/Floyd-Fork_SSOT.md`                       |
| `Issues/`            | Bugs, blockers, tasks, help-desk ledger          | `Issues/Floyd-Fork_ISSUES.md`                   |
| `.floyd/`            | Agent working state, session logs, runtime cache | `.floyd/agent_log.jsonl`                        |
| Project source files | Your actual work                                 | Any file in the project tree not listed below   |

### Where You Do NOT Write

| Location          | Reason                                       |
|-------------------|----------------------------------------------|
| `.supercache/`    | Global governance — READ-ONLY for all agents |
| `internal/agent/testdata/` | VCR cassette fixtures — regenerate via tests only |

---

## Project Identity

| Field                | Value                                                                   |
|----------------------|-------------------------------------------------------------------------|
| **Name**             | Floyd-Fork                                                              |
| **Purpose**          | Fork of Charm's Crush (terminal AI coding assistant) with 20 fork-specific enhancements (anti-paralysis engine, runtime agent loader, batch/verify_edit/rollback/symbols/handoff tools, bridge protocol, profile system, noise-aware grep, context file priority, MCP quality gate, dialog UI additions) |
| **Primary Language** | Go 1.26 (go.mod: `go 1.26.2`)                                          |
| **Runtime**          | Go binary (CGO_ENABLED=0, GOEXPERIMENT=greenteagc)                      |
| **Module System**    | Go modules (`github.com/charmbracelet/crush`)                           |
| **Framework**        | Bubble Tea v2 (TUI), Fantasy (LLM provider abstraction), Glamour v2 (markdown rendering) |
| **Database**         | SQLite via sqlc (migrations in `internal/db/migrations/`)               |
| **Port**             | **N/A** — CLI tool, no port binding. No claim in port-registry.json needed. |
| **Repository**       | github.com/CaptainPhantasy/crush (origin), github.com/charmbracelet/crush (upstream) |
| **Current Phase**    | Active development (post-upstream-merge stabilization)                 |

---

## Project Structure

```
Floyd-Fork/
├── main.go                          # CLI entry point (cobra via internal/cmd)
├── internal/
│   ├── app/app.go                   # Top-level wiring: DB, config, agents, LSP, MCP
│   ├── cmd/                         # CLI commands (root, run, login, models, stats)
│   ├── config/
│   │   ├── config.go                # Config struct, appName="floyd", agent definitions
│   │   ├── load.go                  # floyd.json loading and validation
│   │   └── provider.go              # Provider configuration and model resolution
│   ├── agent/
│   │   ├── agent.go                 # SessionAgent: runs LLM conversations per session
│   │   ├── coordinator.go           # Coordinator: manages named agents
│   │   ├── prompts.go               # Loads Go-template system prompts
│   │   ├── templates/               # System prompt templates (coder.md.tpl, etc.)
│   │   └── tools/                   # All built-in tools (bash, edit, view, grep, etc.)
│   │       └── mcp/                 # MCP client integration
│   ├── agents/                      # Runtime agent loader (fork-specific)
│   ├── bridge/                      # Bridge protocol for desktop integration (fork)
│   ├── session/session.go           # Session CRUD backed by SQLite
│   ├── message/                     # Message model and content types
│   ├── db/                          # SQLite via sqlc, with migrations
│   ├── lsp/                         # LSP client manager, auto-discovery
│   ├── ui/                          # Bubble Tea v2 TUI
│   ├── permission/                  # Tool permission checking
│   ├── skills/                      # Skill file discovery and loading
│   ├── shell/                       # Bash command execution with background jobs
│   ├── event/                       # Telemetry (PostHog)
│   ├── pubsub/                      # Internal pub/sub
│   ├── filetracker/                 # Tracks files touched per session
│   └── history/                     # Prompt history
├── profiles/                        # YAML profile system (fork-specific, 8 files)
├── SSOT/                            # Project status and decisions
├── Issues/                          # Bug and task tracking
├── .floyd/                          # Agent working state
├── AGENTS.md                        # Project development guide
└── FLOYD.md                         # This file
```

---

## Build & Verify Commands

| Action         | Command                                                        | Expected Result             |
|----------------|----------------------------------------------------------------|-----------------------------|
| **Build**      | `CGO_ENABLED=0 GOEXPERIMENT=greenteagc go build .`            | Exit 0, produces `crush` binary |
| **Test**       | `CGO_ENABLED=0 GOEXPERIMENT=greenteagc go test ./...`         | Exit 0 (33/34 packages; glm-5.1 requires external Hyper API) |
| **Lint**       | `task lint` or `golangci-lint run`                            | Exit 0                      |
| **Format**     | `gofmt -w .` (gofumpt preferred but may not be on PATH)       | Exit 0                      |
| **Start**      | N/A — CLI tool, run via `go run .` or built binary             | Interactive TUI starts      |
| **Dev**        | `task dev` (runs with profiling enabled)                       | Live TUI session            |

### Verification sequence after any change:
```bash
CGO_ENABLED=0 GOEXPERIMENT=greenteagc go build . && \
CGO_ENABLED=0 GOEXPERIMENT=greenteagc go test ./...
```

---

## Port Allocation

This project is a CLI tool. No port binding. No claim needed in
`port-registry.json`.

---

## Project-Specific Rules

| #   | Rule                                                                | Rationale                                                     |
|-----|---------------------------------------------------------------------|---------------------------------------------------------------|
| R1  | Config files use `floyd.json`, not `crush.json`                    | Fork identity: `appName="floyd"` in config.go:25             |
| R2  | Binary is still named `crush` — do not rename                       | Upstream compat; only config identity was forked             |
| R3  | Always build with `CGO_ENABLED=0 GOEXPERIMENT=greenteagc`          | Static binary, Green Tea GC required by upstream             |
| R4  | Commit style: semantic commits (`feat:`, `fix:`, `chore:`, etc.)   | Consistent with upstream convention                          |
| R5  | Comments: capital letters, end with periods, wrap at 78 columns     | Enforced by `task lint`                                      |
| R6  | `origin` = CaptainPhantasy/crush, `upstream` = charmbracelet/crush  | Do not push to upstream without explicit approval            |
| R7  | Stale VCR cassettes in `internal/agent/` are a known accepted issue | Upstream test fixtures; do not delete without understanding  |
| R8  | glm-5.1 test failure is pre-existing and accepted                   | Requires external Hyper API (`hyper.charm.land`) credentials  |

---

## Known Patterns & Lessons

| Pattern                     | Trigger                                  | Fix                                                   | Confidence |
|-----------------------------|------------------------------------------|-------------------------------------------------------|------------|
| style-hallucination         | After upstream merge touching `internal/ui/styles/` | Map hallucinated fields to actual `Styles` struct: `Base`→`Dialog.NormalItem`, `HalfMuted`→`Dialog.SecondaryText`, `Subtle`→`Dialog.ListItem.InfoBlurred`, etc. | 1.0 |
| config-filename-mismatch    | Test fails looking for `crush.json`      | Rename to `floyd.json` in test files                  | 1.0        |
| premature-return             | Commands not appearing in command palette | Check for early returns before command registration    | 1.0        |

---

## Environment Variables

All configuration is via `floyd.json` file or CLI flags. No environment
variables are required for the application itself.

Provider API keys (ANTHROPIC_API_KEY, OPENAI_API_KEY, etc.) are configured
per-provider in `floyd.json` or via environment variables documented in
upstream's provider configuration.

---

## Execution Contract

Before claiming any task complete, provide:

1. **Exact action taken** — what you did, specifically
2. **Direct evidence** — file path + line, command + output, diff, or
   screenshot
3. **Verification result** — run the verification sequence above, all must
   exit 0
4. **Status** — mark COMPLETE only after steps 1-3 are proven

See `.supercache/contracts/execution-contract.md` for the full contract.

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
