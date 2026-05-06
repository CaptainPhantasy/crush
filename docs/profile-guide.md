# Floyd Harness Consolidation — User Guide

## Quick Start

```bash
# List available profiles
floyd profile list

# Run with a specific profile
floyd --profile 10x run "implement auth"

# Show profile details
floyd profile show forensic

# Launch desktop GUI
floyd desktop
floyd desktop --profile superfloyd
```

## Profiles

All 8 former harness binaries are now profiles in a single `floyd` binary:

| Profile | Former Binary | Purpose |
|---------|--------------|---------|
| default | floyd-ff-real | General-purpose coding |
| 10x | floyd-10x | High-output mode |
| creative | floyd-creative | Creative/exploratory tasks |
| forensic | floyd-forensic | Code archaeology and debugging |
| stability | floyd-stability | Stability-focused changes |
| surgical | floyd-surgical | Precise, minimal changes |
| superfloyd | superfloyd-real | Full-capability mode |
| test | fork-real / test-real | Testing and experimentation |

## Profile Resolution Order

`floyd` searches for profiles in this order:

1. `~/.floyd/profiles/<name>.yaml`
2. `./profiles/<name>.yaml` (relative to working directory)

## CLI Reference

### Global Flags

| Flag | Description |
|------|-------------|
| `--profile <name>` | Load a named profile (mutually exclusive with `--data-dir`) |
| `--data-dir <path>` | Custom data directory |
| `--debug` | Enable debug logging |
| `--cwd <path>` | Working directory |

### Subcommands

| Command | Description |
|---------|-------------|
| `run` | Start an interactive session (default) |
| `profile list` | List available profiles |
| `profile show <name>` | Show profile details |
| `desktop` | Launch Electron GUI shell |
| `dirs` | Show data directories |

## Migration from Old Binaries

If you have scripts that call old binary names (e.g., `floyd-10x`), run the migration script:

```bash
sudo ./scripts/migrate-symlinks.sh
```

This creates wrapper scripts at `/usr/local/bin/` that route old names through the unified binary:

- `floyd-ff-real` → `floyd --profile default "$@"`
- `floyd-10x` → `floyd --profile 10x "$@"`
- `floyd-creative` → `floyd --profile creative "$@"`
- etc.

## Bridge Protocol

The Go binary communicates with MCP servers (TS/Node) via JSON-RPC 2.0 over stdio. See `docs/bridge-protocol.md` for the full specification.

## Desktop Mode

```bash
# Launch with default profile
floyd desktop

# Launch with specific profile
floyd desktop --profile superfloyd

# Verbose mode (shows Electron debug output)
floyd desktop --verbose
```

The desktop mode spawns an Electron window backed by the Go binary. The Go process replaces the former Node.js Express server.

## File Locations

| Path | Purpose |
|------|---------|
| `~/.floyd/profiles/` | User profiles (YAML) |
| `./profiles/` | Project-local profiles (YAML) |
| `./docs/bridge-protocol.md` | IPC protocol specification |
| `./docs/cli-subcommands.md` | CLI design document |
| `./docs/desktop-extraction.md` | Desktop component analysis |
| `./scripts/migrate-symlinks.sh` | Migration script for old binary names |
| `./desktop/` | Electron shell (main.js, preload.js, index.html) |
| `./bridge-ts/` | TypeScript bridge SDK |
| `./internal/bridge/` | Go bridge package |
| `./internal/profile/` | Go profile package |
