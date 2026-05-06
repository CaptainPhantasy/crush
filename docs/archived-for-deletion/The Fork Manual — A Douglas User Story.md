# The Fork Manual — A Douglas User Story

> Based on the official Crush SDK documentation (github.com/charmbracelet/crush)
> and the actual `fork` binary built from `/Volumes/Storage/Floyd-Fork` at commit `d3e86faa`.

---

## What Fork Is

Fork is Douglas's custom build of the Charm Crush agent — a terminal-based AI coding assistant. It connects to LLMs (Claude, GPT, Gemini, GLM, etc.), reads Douglas's codebase, and uses real tools (file editing, grep, bash, MCP servers) to do actual work. It is not a chatbot. It is a co-worker that lives in the terminal.

The binary name is `fork`. It lives at `/usr/local/bin/fork`. It is completely separate from the `ff` command (which runs the production Legacy AI Floyd harness). They share nothing — different binary, different data directory, different config.

---

## The Two Modes

Everything Douglas does with `fork` is either **interactive** (a conversation) or **non-interactive** (a one-shot command). There is no third mode.

---

## Interactive Mode — The Daily Driver

```bash
fork
```

That's it. Douglas opens a terminal in his project directory, types `fork`, and gets a conversation. The agent reads `AGENTS.md` or `CRUSH.md` if they exist, loads any configured LSPs and MCPs, and presents a prompt. Douglas types what he needs. Fork does the work, shows the diffs, asks for permission before running dangerous tools, and waits for the next request.

### Starting in a Specific Project

```bash
fork --cwd /Volumes/Storage/Floyd-Fork
```

Douglas is in his home directory but wants to work on the fork source. The `--cwd` flag tells fork to treat that directory as the project root, regardless of where Douglas actually is.

### Continuing Where He Left Off

```bash
fork --continue
```

Douglas had a session going yesterday. He was mid-refactor. `--continue` (or `-C`) picks up the most recent session with all its context, file reads, and conversation history intact.

```bash
fork --session abc123
```

Douglas has multiple projects. He knows the session ID from last time (fork shows it in the session list). `-s` resumes that specific session instead of the most recent one.

### Yolo Mode — For When Douglas Trusts The Machine

```bash
fork --yolo
```

Normally, fork asks for permission before every `bash` command, every `edit`, every `write`. Douglas finds this slow when he's doing bulk refactoring on a branch he doesn't care about. `--yolo` (or `-y`) auto-accepts every permission prompt. Fork runs wild. Douglas accepts the risk. He does not use this on main.

### Debug Mode — When Something Is Wrong

```bash
fork --debug
```

Fork is making weird decisions or a tool keeps failing. `--debug` (or `-d`) dumps internal logging to the screen and to `.crush/logs/crush.log`. Douglas can see exactly which LLM calls are being made, what tool descriptions are loaded, and where things break. He pairs this with `fork logs --follow` in another terminal pane.

---

## Non-Interactive Mode — `fork run`

```bash
fork run "prompt"
```

Douglas doesn't always need a conversation. Sometimes he just wants an answer or a one-shot transformation. `fork run` fires a single prompt, gets the response, prints it, and exits. No session. No conversation loop.

### Piping Input

```bash
cat main.go | fork run "Explain what this file does"
```

Douglas pipes a file into fork's stdin. Fork reads it as context, answers the prompt, and exits. The file content becomes part of the prompt — fork doesn't need to read it from disk.

```bash
curl -s https://example.com/api/docs | fork run "Generate Go client functions for this API"
```

Douglas fetches an API doc from the web and pipes it straight to fork. Fork generates the Go code. Douglas redirects the output to a file:

```bash
fork run "Generate a README for this project" > README.md
```

### Choosing a Specific Model

```bash
fork run -m anthropic/claude-sonnet-4 "Refactor this function to be more readable" <<< handler.go
```

Douglas's default model is set in `crush.json`, but sometimes he wants a different one. `-m` (or `--model`) accepts either a model name (`claude-sonnet-4`) or a provider/name pair (`anthropic/claude-sonnet-4`) to disambiguate when multiple providers offer the same model.

```bash
fork run --small-model "Quick: what does this regex do?" <<< '^[a-z]+\.\d{4}$'
```

`--small-model` uses the configured small/fast model instead of the primary. Good for quick questions that don't need a heavyweight model.

### Continuing a Session Non-Interactively

```bash
fork run --continue "Now add unit tests for that function"
```

Douglas had an interactive session earlier where he asked fork to write a function. Now he wants to follow up from the command line (maybe he's in a script). `--continue` loads the last session's context, sends the new prompt, prints the result, and exits.

```bash
fork run --session abc123 "What was the conclusion about the database schema?"
```

Same thing but for a specific session.

### Quiet and Verbose

```bash
fork run --quiet "Summarize this" <<< long_file.txt
```

`--quiet` (or `-q`) suppresses the spinner and progress output. Only the answer is printed. Useful when piping output to another command.

```bash
fork run --verbose "Debug why this test fails" <<< test_output.txt
```

`--verbose` (or `-v`) shows internal logs alongside the response. Douglas uses this when fork's answer seems wrong and he wants to see what context it had.

---

## Session Management

Fork stores every conversation as a session. Sessions persist across terminal closings, reboots, and coffee breaks.

### Listing Sessions

```bash
fork session list
```

Douglas wants to see what he's been working on. This prints a table of all sessions with IDs, titles, timestamps, and model used.

### Inspecting a Session

```bash
fork session show abc123
```

Douglas wants to see what happened in a specific session — the prompts, the responses, the files that were touched. `show` prints the full session details.

### The Last Session

```bash
fork session last
```

Quick shortcut. Shows the most recent session's details without needing the ID.

### Renaming a Session

```bash
fork session rename abc123 "GLM-5 Benchmark Refactor"
```

Douglas has 40 sessions. The auto-generated titles aren't helpful. He renames them to something meaningful so he can find them later.

### Deleting a Session

```bash
fork session delete abc123
```

Douglas tried something that didn't work out. He deletes the session to keep his list clean.

---

## Server Mode

```bash
fork server
```

Fork can run as a persistent background server (daemon). Instead of starting a new process for every session, the server stays running and accepts connections. This is faster for repeated use because the LLM connections, LSPs, and MCPs stay warm.

```bash
fork server --host unix:///tmp/fork.sock
```

Douglas specifies a custom socket path. The default is `unix:///tmp/crush-501.sock`. He might change this to avoid colliding with the production `ff` server.

---

## Logs

```bash
fork logs
```

Prints the last 1000 lines of fork's internal log. Douglas checks this when a tool fails silently or an MCP server disconnects.

```bash
fork logs --tail 50
```

Only the last 50 lines. Good for a quick check.

```bash
fork logs --follow
```

Live tail. Douglas runs this in a split terminal pane while working interactively. He sees tool calls, LLM requests, MCP connections, and errors in real time.

---

## Model and Provider Management

### Listing Available Models

```bash
fork models
```

Shows every model from every configured provider. Douglas checks this before starting a session to make sure his API keys are working and the models he expects are available.

### Updating Providers

```bash
fork update-providers
```

Fork auto-updates its provider list from the Catwalk repository, but Douglas can force a manual update. This pulls the latest model metadata — pricing, context windows, new models.

```bash
fork update-providers --source hyper https://hyper.example.com
```

Updates the Hyper provider from a custom URL. Douglas uses this when he's testing a new provider endpoint.

```bash
fork update-providers embedded
```

Resets providers to the versions that were compiled into the binary at build time. Douglas uses this when a bad provider update breaks something.

### Logging In

```bash
fork login anthropic
fork login openai
fork login google
```

Opens a browser-based login flow or prompts Douglas for his API key. The key gets stored in fork's config. Douglas only needs to do this once per provider.

---

## Project and Directory Management

### Listing Projects

```bash
fork projects
```

Shows all directories where fork has session data. Douglas uses this to remember which projects he's been working on.

```bash
fork projects --json
```

Machine-readable output. Douglas pipes this into `jq` when he's scripting something.

### Checking Directories

```bash
fork dirs
```

Prints the config and data directories fork is using. Douglas runs this when he's not sure where fork is reading config from or writing session data to.

```bash
fork dirs config
fork dirs data
```

Prints them individually. Useful in scripts: `cd $(fork dirs config)`.

---

## Configuration

Fork reads config from these locations in priority order:

1. `.crush.json` (in the project directory)
2. `crush.json` (in the project directory)
3. `$HOME/.config/floyd/crush.json` (global — note: fork uses "floyd" not "crush" in the path)

For Douglas, the most important config file is `crush.json` in each project. Here's what he configures:

### Provider Setup

```json
{
  "providers": {
    "anthropic": {
      "type": "anthropic",
      "api_key": "$ANTHROPIC_API_KEY",
      "models": [
        {
          "id": "claude-sonnet-4-20250514",
          "name": "Claude Sonnet 4",
          "context_window": 200000,
          "default_max_tokens": 50000
        }
      ]
    },
    "openai-compat": {
      "type": "openai-compat",
      "base_url": "https://openrouter.ai/api/v1",
      "api_key": "$OPENROUTER_API_KEY",
      "models": [
        {
          "id": "google/gemini-2.5-pro",
          "name": "Gemini 2.5 Pro",
          "context_window": 1000000
        }
      ]
    }
  }
}
```

Douglas adds his providers. He uses environment variables for API keys (`$ANTHROPIC_API_KEY`) so they don't end up in git.

### LSP Setup

```json
{
  "lsp": {
    "go": {
      "command": "gopls",
      "env": { "GOTOOLCHAIN": "go1.26.2" }
    },
    "typescript": {
      "command": "typescript-language-server",
      "args": ["--stdio"]
    }
  }
}
```

Douglas adds LSPs so fork gets real-time diagnostics (errors, warnings, type info) while editing — the same way his IDE does.

### MCP Servers

```json
{
  "mcp": {
    "web-reader": {
      "type": "stdio",
      "command": "npx",
      "args": ["@anthropic-ai/mcp-web-reader"],
      "timeout": 30
    },
    "github-copilot": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/",
      "headers": {
        "Authorization": "Bearer $GH_PAT"
      }
    }
  }
}
```

Douglas adds MCP servers for capabilities fork doesn't have built-in: web reading, GitHub operations, database access, etc.

### Tool Permissions

```json
{
  "permissions": {
    "allowed_tools": ["view", "ls", "grep", "edit", "glob"]
  }
}
```

Douglas pre-approves safe tools so fork doesn't ask permission every time it wants to read a file. He leaves `bash` and `write` unapproved so he gets asked before destructive operations.

### Disabling Tools

```json
{
  "options": {
    "disabled_tools": ["sourcegraph"]
  }
}
```

Douglas doesn't want fork using certain tools. They're completely hidden from the agent.

### Context Paths

```json
{
  "options": {
    "context_paths": ["AGENTS.md", "docs/architecture.md"]
  }
}
```

Douglas tells fork to always load specific files as context at the start of every session.

---

## Ignoring Files

Fork respects `.gitignore` by default. Douglas can also create `.crushignore` for files he wants in git but doesn't want fork to see:

```
# .crushignore
secrets/
*.env
large-datasets/
```

---

## Environment Variables

Douglas has these in his `.zshrc`:

```bash
# API Keys
export ANTHROPIC_API_KEY="sk-ant-..."
export OPENAI_API_KEY="sk-..."
export OPENROUTER_API_KEY="sk-or-..."

# Disable metrics (Douglas prefers privacy)
export CRUSH_DISABLE_METRICS=1

# Disable auto-provider-updates (Douglas manages his own)
export CRUSH_DISABLE_PROVIDER_AUTO_UPDATE=1

# Custom config location (if needed)
export CRUSH_GLOBAL_CONFIG="$HOME/.config/floyd/crush.json"
```

---

## A Day in Douglas's Life with Fork

### Morning: Bug Fix

Douglas opens his terminal. A bug came in overnight.

```bash
cd /Volumes/Storage/Floyd-Fork
fork --continue
```

He continues yesterday's session. The context is still there — the files fork read, the decisions they made together. He describes the bug. Fork reads the relevant code, finds the issue, proposes an edit. Douglas approves. Fork runs the tests. They pass. Done.

### Midday: Bulk Refactoring

Douglas needs to rename a function across 30 files. This is tedious by hand.

```bash
fork --yolo
```

He starts in yolo mode because he's on a feature branch and doesn't care about individual permission prompts. He tells fork to rename `getUserByID` to `FetchUser` everywhere. Fork uses grep to find all occurrences, edits each file, runs the tests, reports back. Douglas reviews the diff with `git diff`. Clean.

### Afternoon: One-Shot Question

Douglas is debugging a weird regex. He doesn't need a full session.

```bash
fork run --small-model "What does this regex match? /^(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.(?:25[0-5]|2[0-4]\d|[01]?\d\d?)$/"
```

Fork answers: "That matches an IPv4 address." Douglas gets his answer and moves on.

### Evening: Documentation Generation

Douglas wants to update the README before pushing.

```bash
fork run "Generate a README for this project based on the codebase" > README.md
```

Fork reads the project, generates a comprehensive README, and Douglas redirects it to a file. He reviews it, tweaks a few things, and commits.

### Late Night: Debugging a Broken MCP

Fork keeps failing when trying to use an MCP tool. Douglas opens two terminals:

Terminal 1:
```bash
fork --debug
```

Terminal 2:
```bash
fork logs --follow
```

He works in Terminal 1 while watching the debug output in Terminal 2. He sees the MCP connection is timing out. He checks the MCP server process, restarts it, and fork reconnects automatically.

---

## The Full Flag Reference

### Global Flags (work with any command)

| Flag | Short | What It Does |
|------|-------|-------------|
| `--cwd <path>` | `-c` | Set the working directory (project root) |
| `--data-dir <path>` | `-D` | Override where fork stores session data |
| `--debug` | `-d` | Enable verbose internal logging |
| `--help` | `-h` | Show help for the current command |
| `--host <addr>` | `-H` | Connect to a running fork server (e.g., `unix:///tmp/crush-501.sock`) |
| `--version` | `-v` | Print the version and exit |
| `--yolo` | `-y` | Auto-accept all tool permissions |

### Interactive Mode Flags

| Flag | Short | What It Does |
|------|-------|-------------|
| `--continue` | `-C` | Resume the most recent session |
| `--session <id>` | `-s` | Resume a specific session by ID |

These are used when starting fork without a subcommand: `fork -C`, `fork -s abc123`.

### `fork run` Flags

| Flag | Short | What It Does |
|------|-------|-------------|
| `--continue` | `-C` | Continue the most recent session |
| `--model <model>` | `-m` | Use a specific model (e.g., `anthropic/claude-sonnet-4`) |
| `--quiet` | `-q` | Suppress spinner, only print the answer |
| `--session <id>` | `-s` | Continue a specific session |
| `--small-model` | | Use the configured small/fast model |
| `--verbose` | `-v` | Show internal logs alongside the response |

### `fork logs` Flags

| Flag | Short | What It Does |
|------|-------|-------------|
| `--follow` | `-f` | Tail the log in real time |
| `--tail <n>` | `-t` | Show only the last N lines (default: 1000) |

### `fork server` Flags

| Flag | Short | What It Does |
|------|-------|-------------|
| `--host <addr>` | `-H` | Server host (TCP or Unix socket) |

### `fork update-providers` Flags

| Flag | What It Does |
|------|-------------|
| `--source <name>` | Which provider source to update: `catwalk` (default) or `hyper` |

### `fork projects` Flags

| Flag | What It Does |
|------|-------------|
| `--json` | Output as JSON (for scripting) |

### `fork session` Subcommands

| Command | What It Does |
|---------|-------------|
| `fork session list` | List all sessions |
| `fork session show <id>` | Show a session's full details |
| `fork session last` | Show the most recent session |
| `fork session rename <id> <title>` | Rename a session |
| `fork session delete <id>` | Delete a session |

### `fork dirs` Subcommands

| Command | What It Does |
|---------|-------------|
| `fork dirs` | Print all directories |
| `fork dirs config` | Print the config directory |
| `fork dirs data` | Print the data directory |

---

## Douglas's Relationship to `ff`

Douglas has two agents on his machine:

| | `ff` (Production) | `fork` (Experimental) |
|---|---|---|
| Binary | `floyd-ff-real` v5.6.3 | `fork-real` v0.58.1 |
| Source | `/Volumes/Storage/floyd-main` | `/Volumes/Storage/Floyd-Fork` |
| Module | `github.com/legacy-ai/floyd` | `github.com/charmbracelet/crush` |
| Data dir | `~/.floyd-ff` | `~/.floyd-fork` |
| Config | `~/.config/floyd/crush.json` | `~/.config/floyd/crush.json` |
| Purpose | Daily production work | Testing new features and improvements |

They share the same config path (`~/.config/floyd/`) but have separate data directories. Sessions, logs, and cached state are isolated. Douglas can run both simultaneously without conflict. He uses `ff` for real work and `fork` for experimentation.

When `fork` proves stable and the improvements are verified, Douglas rebuilds:

```bash
cd /Volumes/Storage/Floyd-Fork
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /opt/homebrew/libexec/floyd-harnesses/fork-real .
```

And the new features are live on the next `fork` invocation.
