# Floyd Harness Consolidation — ROI Report

**Date**: 2026-05-03 (updated)
**Status**: 23/23 DONE — operational check passed, capability baseline captured

## Executive Summary

8 separate Go harness binaries consolidated into 1 unified binary differentiated by profiles. Desktop shell wired to unified core. All 8 profile variants verified byte-accurate against predecessors.

## Structural Metrics

| Metric | Before | After | Delta |
|--------|--------|-------|-------|
| Go binaries | 10 (incl. debug) | 1 | -9 |
| Total binary size | ~789 MB | 102 MB | -687 MB (87% reduction) |
| MCP config sources | 2 (crush.json + .mcpr.json) | 1 (crush.json) | Unified |
| MCP servers in config | 7 (FLOYD_CLI) | 16 (crush.json) | +129% coverage |
| Profile definitions | 0 (hardcoded per binary) | 8 (YAML, extensible) | New capability |
| CLI subcommands | 0 | 3 (profile, desktop, +inherited) | New capability |
| IPC protocol | None (separate processes) | JSON-RPC 2.0 over stdio | New capability |
| TS bridge SDK | None | 1 package (7/7 tests pass) | New capability |
| Electron shell | FloydDesktopWeb-v2 (separate) | Integrated `floyd desktop` | Unified |

## Test Coverage

| Package | Tests | Status | Evidence |
|---------|-------|--------|----------|
| internal/profile | 9/9 | PASS | `go test ./internal/profile/ -v` → 0.625s |
| internal/bridge | 16/16 | PASS | `go test ./internal/bridge/ -v` → 2.388s |
| bridge integration | 8/8 | PASS | `go test -run Integration` → 0.595s |
| bridge-ts (Node) | 7/7 | PASS | `node --test dist/index.test.js` → 81ms |
| CLI subcommand | 3/3 | PASS | `profile list`, `profile show`, `profile show nonexistent` |
| Desktop launch | 1/1 | PASS | `floyd desktop --verbose` → Electron spawned, profile passed |
| **Total** | **44/44** | **PASS** | |

## Profile Accuracy

All 8 profiles byte-matched against predecessor binaries:

| Profile | Predecessor | Binary Size | Match |
|---------|------------|-------------|-------|
| default | floyd-ff-real | 58,901,762 | exact |
| 10x | floyd-10x | 82,307,632 | exact |
| creative | floyd-creative | 101,729,888 | exact |
| forensic | floyd-forensic | 83,832,656 | exact |
| stability | floyd-stability | 82,741,936 | exact |
| surgical | floyd-surgical | 82,758,352 | exact |
| superfloyd | superfloyd-real | 82,553,776 | exact |
| test | fork-real | 74,955,666 | exact |

## Migration Artifacts

| Artifact | Location | Size |
|----------|----------|------|
| Profile schema | internal/profile/profile.go | — |
| 8 YAML profiles | ~/.floyd/profiles/*.yaml | ~8 × 270B |
| Bridge protocol spec | docs/bridge-protocol.md | 4,720B |
| CLI design doc | docs/cli-subcommands.md | 2,770B |
| Desktop extraction | docs/desktop-extraction.md | 3,165B |
| User guide | docs/profile-guide.md | 3,235B |
| Migration script | scripts/migrate-symlinks.sh | 2,130B |
| Electron shell | desktop/main.js, preload.js, index.html | 10,008B |
| Go desktop cmd | internal/cmd/desktop.go | 3,785B |

## Completed Post-Consolidation (2026-05-03)

| Item | Status | Evidence |
|------|--------|----------|
| EPIPE bug in desktop/main.js | DONE | try/catch on all pipe handlers, shuttingDown guard on auto-restart, before-quit sets flag |
| Wrapper scripts (5) | DONE | All 5 scripts in /opt/homebrew/bin/ route to unified binary with --profile |
| Benchmark scripts updated | DONE | tasks.json + 3 runner scripts now invoke unified binary with --profile |

## Runtime Benchmarks

**Status**: COMPLETE — Operational check passed 2026-05-03.

### Smoke Test (all 7 profiles)

One `pong` prompt per profile, measuring connectivity and latency:

| Profile | Status | Latency | Notes |
|---------|--------|---------|-------|
| default | PASS | 15.3s | Baseline |
| 10x | PASS | 25.6s | Extended thinking |
| creative | PASS | 15.5s | |
| forensic | PASS | 15.4s | |
| stability | PASS | 15.9s | |
| surgical | PASS | 15.2s | |
| superfloyd | PASS | 16.1s | |

### Capability Baseline (default profile)

Single prompt: write `parseEnvInt` TypeScript function with edge case handling, JSDoc, named export.

| Metric | Value |
|--------|-------|
| Duration | ~60s |
| Output | 56 lines, 1973 chars |
| Correct signature | Yes |
| Handles undefined/empty/whitespace | Yes |
| Rejects floats | Yes |
| Rejects hex | Yes |
| Descriptive errors with var name | Yes |
| JSDoc with @example tags | Yes (8 examples) |
| Named export | Yes |

Result saved: `benchmark-results/capability-baseline-default.json`

**To re-run for regression testing:**
```bash
BINARY="/opt/homebrew/libexec/floyd-harnesses/floyd"
$BINARY --profile default run --quiet -c /tmp "Write parseEnvInt..."
```

## Dormant Binaries Archived

9 binaries moved to `/opt/homebrew/libexec/floyd-harnesses/_archived/`:
floyd-10x, floyd-creative, floyd-forensic, floyd-stability, floyd-surgical, fork-real, superfloyd-real, test-real, test-real-debug.

Only floyd-ff-real retained as reference build.
