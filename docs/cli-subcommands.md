# CLI Subcommand Design

**Version:** 1.0
**Date:** 2026-04-25

## Command Tree

```
floyd                          Default: interactive TUI mode
floyd run <prompt>             Non-interactive run (exists)
floyd profile list             List available profiles
floyd profile show <name>      Display profile configuration
floyd benchmark run            Run benchmark suite (future)
floyd dirs                     Print directories (exists)
floyd projects                 Manage projects (exists)
floyd logs                     View session logs (exists)
floyd stats                    Usage statistics (exists)
floyd session                  Session management (exists)
floyd schema                   Schema commands (exists)
floyd login                    Provider login (exists)
floyd version                  Print version
```

## Flags

| Flag | Scope | Purpose |
|------|-------|---------|
| `--profile <name>` | Persistent | Load a named profile |
| `-D, --data-dir` | Persistent | Custom data directory (mutually exclusive with --profile) |
| `-c, --cwd` | Persistent | Working directory |
| `-d, --debug` | Persistent | Debug mode |
| `-y, --yolo` | Run | Auto-accept all permissions |
| `-q, --quiet` | Run | Suppress TUI output |
| `-s, --session` | Run | Continue session by ID |
| `-C, --continue` | Run | Continue most recent session |

## New Subcommands

### `floyd profile list`

Lists all available profiles from `~/.floyd/profiles/` and `./profiles/`.

Output (TTY): table with Name, DataDir, ReplacesBinary columns.
Output (non-TTY): one profile name per line.

### `floyd profile show <name>`

Displays the full YAML configuration for a named profile.

### `floyd benchmark run` (future placeholder)

Placeholder for benchmark execution. Prints "not yet implemented" message.
Full implementation depends on task-2 benchmark suite execution.

### `floyd version`

Prints version string (delegates to existing -v flag behavior).

## Existing Subcommands (unchanged)

- `floyd run` — already has `--profile`, `--quiet`, `--yolo`, `--session`, `--continue`
- `floyd dirs` — prints config/data directories
- `floyd projects` — project management
- `floyd logs` — session log viewer
- `floyd stats` — usage statistics
- `floyd session` — session management
- `floyd schema` — schema operations
- `floyd login` — provider authentication

## Migration from Old Binaries

Old pattern: `floyd-10x run "prompt"` (separate binary per profile)
New pattern: `floyd --profile 10x run "prompt"` (single binary)

The migration script (task-16) creates wrapper symlinks:
- `/usr/local/bin/floyd-10x` → shell script that calls `floyd --profile 10x "$@"`

## Gate

`floyd --profile=10x run "fix the bug"` works end-to-end (already verified in task-7).
