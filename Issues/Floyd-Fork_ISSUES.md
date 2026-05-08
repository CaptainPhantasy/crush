# Floyd-Fork Issues Ledger
**Created:** 2026-04-26T21:22:04-0400
**Governance:** .supercache/ v1.7.0

> **Compliance Notice:** This file must match the structure at
> `.supercache/templates/issues-template.md`. This is the living help-desk
> and issue tracker for **Floyd-Fork**.

---

## How to use this document

- This is the living help-desk for repo operations, CI/CD, bugs, and
  blockers for Floyd-Fork.
- Every new issue is added as a row in the **Issues Ledger** below with a
  fresh `ISSUE-NNNN` ID.
- Every significant update to an issue appends a timestamped entry to the
  **Change Log** at the bottom of this file.
- **Never overwrite historical facts.** Updates append; they do not replace.

---

## Status definitions

| Status | Meaning |
|---|---|
| **New** | Captured; not yet triaged |
| **Triaged** | Scoped; priority set; owner assigned |
| **In progress** | Active work underway |
| **Blocked** | Cannot proceed; blocker and next unblock action recorded |
| **Resolved** | Fix implemented; proof attached |
| **Verified** | Fix confirmed by rerun, test, or log evidence |
| **Closed** | Complete and stable; no further action expected |

Issues move forward through these states. Backward transitions are allowed if
new information invalidates an earlier state (e.g., a Closed issue reopens if
the bug recurs).

---

## Issues Ledger

| ID | Created | Title | Status | Owner | Evidence / Links | Resolution Proof |
|---|---|---|---|---|---|---|
| ISSUE-0001 | 2026-04-26 21:30 EDT | EPIPE crash in desktop/main.js on shutdown | Closed | Floyd | desktop/main.js:124 shuttingDown=true in before-quit; :51 !shuttingDown guard on auto-restart; :38,42,50,52 try/catch on console writes; node -c EXIT:0 | node -c main.js EXIT:0; all handlers properly closed (lines 39,43,55) |
| ISSUE-0002 | 2026-04-26 21:30 EDT | 5 wrapper scripts in /opt/homebrew/bin point to archived binaries | Closed | Floyd | All 5 rewritten to exec /opt/homebrew/libexec/floyd-harnesses/floyd --profile <name> "$@" | floyd-10x profile show 10x EXIT:0; floyd-creative/forensic/stability/surgical profile show EXIT:0 |
| ISSUE-0003 | 2026-04-26 21:30 EDT | behavior-manifests.md (task-3) missing from repo | Closed | Floyd | find + git log --all returned zero results; file never existed in repo; prior DONE claim was false | No file to restore; task was hallucinated as complete in prior session |
| ISSUE-0004 | 2026-05-07 10:00 EDT | Upstream merge v0.59→v0.66 — 234 files staged | Verified | Floyd | `git merge upstream/main` commit 8da21862; 0 conflict markers | `git log --oneline -5` shows merge commit; tree clean |
| ISSUE-0005 | 2026-05-07 10:30 EDT | Style field hallucinations in 6 dialog files after merge | Verified | Floyd | Styles struct reorganized upstream; hallucinated fields: Base, HalfMuted, Subtle, Muted, GreenLight, BlueLight, Error, Primary | go build EXIT:0 after mapping to actual fields (Dialog.NormalItem, Dialog.SecondaryText, etc.) |
| ISSUE-0006 | 2026-05-07 10:45 EDT | Unused lipgloss import in config_audit.go | Verified | Floyd | internal/ui/dialog/config_audit.go:12 | go build EXIT:0 after removal |
| ISSUE-0007 | 2026-05-07 11:00 EDT | Dead code in commands.go — premature return | Verified | Floyd | Transparent/quit command additions after early return in commands.go | go build EXIT:0 after reordering |
| ISSUE-0008 | 2026-05-07 11:15 EDT | Config test filename bug — 8 occurrences of "crush.json" | Verified | Floyd | internal/config/reload_hooks_test.go, internal/config/store_test.go | go test ./internal/config/... EXIT:0 after rename to "floyd.json"; commit 15dd3fab |
| ISSUE-0009 | 2026-05-07 11:30 EDT | glm-5.1 test failure — external Hyper API required | Closed | Floyd | internal/agent/TestCoderAgent/glm-5.1; Post "https://hyper.charm.land/v1/chat/completions": requested interaction not found | Pre-existing on HEAD~1; requires external API credentials; accepted as known issue |
| ISSUE-0010 | 2026-05-07 12:00 EDT | Governance drift — version pin 1.6.2 vs canonical 1.7.0 | Verified | Floyd | .floyd/.supercache_version was 1.6.2; canonical VERSION at /Volumes/SanDisk1Tb/.supercache/VERSION is 1.7.0 | Bumped to 1.7.0; FLOYD.md, SSOT, Issues all reconciled |
| ISSUE-0011 | 2026-05-07 12:00 EDT | FLOYD.md unfilled template (v1.5.0, all placeholders empty) | Verified | Floyd | All <!-- --> placeholders, {{PORT}} tokens, generic src/index.ts structure | Rewritten with actual Go project facts: Go 1.26, Bubble Tea v2, CLI/no port, build commands, fork rules |
| ISSUE-0012 | 2026-05-07 12:00 EDT | SSOT unfilled template (v1.5.0, zero facts) | Verified | Floyd | All Architecture Facts, Stack, Decisions, Dependencies sections empty | Rewritten with verified architecture facts, 20 fork features, merge decisions, dependency table |
| ISSUE-0013 | 2026-05-07 12:00 EDT | Issues ledger stale (v1.5.0, no May issues tracked) | Verified | Floyd | Only 3 issues from 2026-04-26; no merge work tracked | Updated to v1.7.0 header; added ISSUE-0004 through ISSUE-0013 for May work |

<!-- Each new issue gets its own row. Keep rows compact; if a row needs more detail, -->
<!-- create a companion file at Issues/NNNN-brief-description.md and link it in Evidence. -->

---

## Required fields per issue

Every row above MUST have:

1. **ID** — `ISSUE-NNNN`, monotonically increasing, never reused
2. **Created** — `YYYY-MM-DD HH:MM TZ` when the issue was first captured
3. **Title** — one-line summary
4. **Status** — from the status table above
5. **Owner** — assigned person, or "Unassigned"
6. **Evidence / Links** — logs, screenshots, commands, failing step, related
   file paths, companion issue file if present
7. **Resolution Proof** — how the fix was verified; "N/A" until Resolved or
   later

If any field is missing, the row is non-compliant and must be corrected.

---

## Per-issue detail files (optional)

For issues that need more than a single ledger row, create a companion file:

```
Issues/
├── Floyd-Fork_ISSUES.md       (this file — the ledger)
├── 0001-brief-description.md        (deep detail for ISSUE-0001)
├── 0002-another-issue.md            (deep detail for ISSUE-0002)
└── ...
```

Link the companion file from the ledger row's Evidence / Links column.

Companion files should contain:

- Full reproduction steps
- Observed vs expected behavior
- Logs and error messages
- Suspected root cause
- Proposed fix(es) with tradeoffs
- Verification plan

---

## Change Log (append-only)

- 2026-04-26T21:22:04-0400 — Initialized issues ledger.

- 2026-04-26T22:15:00-0400 — ISSUE-0001 resolved: EPIPE fix wired
  (shuttingDown flag, try/catch, auto-restart guard). ISSUE-0002 resolved:
  5 wrapper scripts rewritten to unified binary. ISSUE-0003 closed:
  behavior-manifests.md never existed in repo (false DONE claim in prior
  session).

- 2026-05-07T14:00:00-0400 — Governance reconciliation to v1.7.0. Added
  ISSUE-0004 through ISSUE-0013 covering upstream merge, style hallucination
  fixes, config test rename, glm-5.1 accepted failure, and governance drift
  repair. All issues Verified or Closed.

<!-- Append new entries BELOW this comment line, keeping them in chronological order. -->
<!-- Never edit or remove existing entries — this is an audit trail. -->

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
