# LLM-Guided Setup: Remote Fork Access from iPhone

## Purpose of This Document

This document is designed to be consumed by an LLM (Claude, GPT, Gemini, GLM, or any other) so that it can guide its user — Douglas Talley — through setting up remote `fork` access from his iPhone to his Mac Mini. The LLM reading this will have complete context about the machines, the network, the software, the commands, and the verification steps. It should never need to ask Douglas a clarifying question. Every ambiguity is resolved here.

---

## Who Douglas Is

- Name: Douglas Talley
- GitHub: `douglastalley1977@gmail.com`
- Primary machine: Mac Mini (`douglass-mac-mini-1`)
- Phone: iPhone (`hnic-iphone`)
- Remote access app: Terminus (iOS SSH client)
- VPN mesh: Tailscale
- AI agent: `fork` (custom build of Charmbracelet Crush)

---

## The Machines

### Mac Mini (Server)

| Property | Value |
|----------|-------|
| Hostname | `douglass-mac-mini-1` |
| Tailscale IP | `100.64.14.51` |
| Tailscale MagicDNS | `douglass-mac-mini-1` (may work depending on MagicDNS config) |
| Local IP | Not relevant — all traffic goes over Tailscale |
| SSH status | sshd is running (`com.openssh.ssh-agent` loaded, `/etc/ssh/sshd_config` present, `~/.ssh/authorized_keys` has 3 keys) |
| macOS user | `douglastalley` |
| Home directory | `/Users/douglastalley` |
| Shell | zsh |
| Package manager | Homebrew at `/opt/homebrew/bin/brew` |
| tmux | 3.6a at `/opt/homebrew/bin/tmux` |
| fork binary | `/usr/local/bin/fork` → wrapper → `/opt/homebrew/libexec/floyd-harnesses/fork-real` |
| fork data dir | `~/.floyd-fork` (set by wrapper script) |
| fork config dir | `~/.config/floyd/` (shared with the `ff` production harness) |
| Project root | `/Volumes/Storage/Floyd-Fork` |
| External storage | `/Volumes/Storage/` contains multiple project directories |

### iPhone (Client)

| Property | Value |
|----------|-------|
| Tailscale device name | `hnic-iphone` |
| Tailscale IP | `100.127.69.21` |
| SSH app | Terminus |
| Status on tailnet | `idle` (connected but not actively transmitting) |

### Other Devices on the Tailnet

| Device | Tailscale IP | OS | Status |
|--------|-------------|-----|--------|
| `admins-macbook-pro` | `100.101.243.118` | macOS | Offline (last seen 2d ago) |
| `floydslabs` | `100.64.199.42` | Linux | Online |
| `ubuntu-s-2vcpu-2gb-nyc3-01` | `100.108.138.101` | Linux | Online |

### Tailscale Notes

- The Mac Mini's Tailscale client version (1.97.231) is newer than the CLI version (1.96.4). This is cosmetic and does not affect functionality.
- All devices are on the same tailnet under `douglas_talley@`.
- No exit node or subnet router is configured. All communication is direct peer-to-peer over the Tailscale mesh.
- MagicDNS may or may not resolve device names. If `ssh douglas_talley@douglass-mac-mini-1` fails, fall back to the Tailscale IP: `ssh douglas_talley@100.64.14.51`.

---

## The Software Stack

### fork

`fork` is a terminal-based AI coding agent. It is a custom build of the open-source Charmbracelet Crush project (github.com/charmbracelet/crush), compiled from source at `/Volumes/Storage/Floyd-Fork` at commit `d3e86faa`.

The binary has two modes:
1. **Interactive** (`fork`) — a conversation-based TUI where Douglas types prompts and the agent uses tools (file editing, grep, bash, LSP, MCP) to do work.
2. **Non-interactive** (`fork run "prompt"`) — fires a single prompt, prints the response, exits.

It also has a **server mode** (`fork server`) that runs as a persistent background daemon, allowing multiple thin clients to connect to it over a Unix socket.

Important: `fork` is NOT the same as `ff`. They are different binaries from different source trees:
- `ff` = production Legacy AI Floyd (`github.com/legacy-ai/floyd`, v5.6.3)
- `fork` = experimental Crush fork (`github.com/charmbracelet/crush`, v0.58.1)

They share the config directory (`~/.config/floyd/`) but have separate data directories (`~/.floyd-ff` vs `~/.floyd-fork`).

### tmux

Terminal multiplexer. Keeps processes running when the SSH session drops. This is critical because iOS kills background apps aggressively — Terminus will disconnect on phone calls, app switches, screen locks, and network handoffs. Without tmux, every disconnect kills fork.

### Terminus

iOS SSH client. Douglas already has it configured with his SSH key for the Mac Mini. It supports tmux control mode.

### Tailscale

WireGuard-based mesh VPN. Provides encrypted peer-to-peer connectivity between all of Douglas's devices. No port forwarding, no public IPs, no firewall configuration needed. All traffic is end-to-end encrypted.

---

## The Architecture

```
┌──────────────────┐                  ┌─────────────────────────────────────┐
│     iPhone       │                  │           Mac Mini                  │
│                  │   Tailscale      │                                     │
│  ┌────────────┐  │   encrypted      │  ┌──────────┐    ┌──────────────┐  │
│  │  Terminus  │──┼──── tunnel ─────┼──│  sshd    │    │  tmux        │  │
│  │  (SSH      │  │   (WireGuard)   │  │  :22     │    │  session     │  │
│  │   client)  │  │                  │  └────┬─────┘    │  "fork"      │  │
│  └────────────┘  │                  │       │          │              │  │
│                  │                  │       └──────────│── fork       │  │
│                  │                  │                  │  (agent      │  │
│                  │                  │                  │   process)   │  │
│                  │                  │                  └──────────────┘  │
└──────────────────┘                  └─────────────────────────────────────┘
```

Data flow:
1. Douglas opens Terminus on iPhone
2. Terminus establishes SSH connection to Mac Mini over Tailscale (port 22, IP 100.64.14.51)
3. Douglas attaches to the tmux session: `tmux attach -t fork`
4. Inside tmux, fork is running (or he starts it: `fork`)
5. Douglas types prompts to fork, fork executes tools on the Mac Mini
6. When iOS kills Terminus, fork continues running in tmux on the Mac Mini
7. Douglas reopens Terminus, reattaches to tmux, picks up where he left off

---

## The Setup Procedure

This is the complete procedure the LLM should guide Douglas through. Each step includes what to do, why it matters, and how to verify it worked.

### Phase 1: Verify Tailscale Connectivity

**Goal:** Confirm the iPhone can reach the Mac Mini over Tailscale.

**Step 1.1:** Check Tailscale status on the Mac Mini.

On the Mac Mini terminal:

```bash
tailscale status
```

Expected output should include:

```
100.64.14.51     douglass-mac-mini-1         douglas_talley@  macOS  -
100.127.69.21    hnic-iphone                 douglas_talley@  iOS    idle
```

The `hnic-iphone` line confirms the iPhone is on the tailnet. `idle` is normal — it means no active traffic but the connection is established.

**If the iPhone is not listed:** Open the Tailscale app on the iPhone. Verify it is connected to the same tailnet (`douglas_talley@`). Toggle off/on if needed. Wait 10 seconds and recheck `tailscale status`.

**Step 1.2:** Test connectivity from Mac Mini to iPhone.

```bash
ping -c 3 100.127.69.21
```

Expected: packets received with low latency (<50ms on same network, higher on cellular).

**If ping fails:** Both devices may be on different network types with relay-only connections. Check Tailscale app on both devices for connection status. Try toggling Tailscale off/on on the iPhone.

### Phase 2: Verify SSH Access

**Goal:** Confirm Terminus on the iPhone can SSH into the Mac Mini.

**Step 2.1:** Confirm sshd is running on the Mac Mini.

```bash
launchctl list | grep ssh
```

Expected output includes:

```
<PID>    <exit code>    com.openssh.ssh-agent
```

If sshd is not running, it needs to be enabled:
- Open System Settings → General → Sharing → Remote Login → Turn On
- Or from terminal: `sudo systemsetup -setremotelogin on`
- This requires administrator privileges. Douglas will need to enter his Mac password.

**Step 2.2:** Confirm SSH keys are configured.

```bash
cat ~/.ssh/authorized_keys
```

Expected: at least 1 key present (currently 3 keys). The Terminus app on the iPhone must have one of these keys configured.

**Step 2.3:** Test SSH from the iPhone.

In Terminus on the iPhone, create a new connection:

- Host: `100.64.14.51` (use the IP address, not the hostname, for reliability)
- Port: `22`
- Username: `douglastalley`
- Authentication: SSH key (select the key configured in Terminus)

Connect. Expected: a shell prompt appears:

```
douglastalley@douglass-mac-mini-1 ~ %
```

**If connection refused:** sshd is not running. Return to Step 2.1.
**If permission denied:** The SSH key in Terminus is not in `~/.ssh/authorized_keys` on the Mac Mini. Douglas needs to copy the public key from Terminus to the Mac Mini's authorized_keys file.
**If connection times out:** Tailscale is not connected on one or both devices. Return to Phase 1.

### Phase 3: Set Up the Persistent tmux Session

**Goal:** Create a tmux session that stays alive between SSH disconnections.

**Step 3.1:** Create the tmux session.

From any terminal on the Mac Mini (or via Terminus SSH):

```bash
tmux new-session -d -s fork -c /Volumes/Storage/Floyd-Fork
```

Breakdown:
- `new-session -d` — create a new session but don't attach (detached, runs in background)
- `-s fork` — name it "fork" for easy reference
- `-c /Volumes/Storage/Floyd-Fork` — set the working directory to the fork project

**Step 3.2:** Verify the session exists.

```bash
tmux ls
```

Expected output:

```
fork: 1 windows (created ...)
```

**Step 3.3:** Test attaching from Terminus.

In Terminus on the iPhone:

```bash
tmux attach -t fork
```

Expected: a shell prompt inside the tmux session, in the `/Volumes/Storage/Floyd-Fork` directory.

The status bar at the bottom of the tmux window confirms you're inside tmux.

**Step 3.4:** Test the disconnection resilience.

Inside the tmux session, start a long-running command:

```bash
sleep 300 && echo "Still here after 5 minutes"
```

Now close Terminus completely (swipe it away on iOS). Wait 10 seconds. Reopen Terminus. SSH back in. Run:

```bash
tmux attach -t fork
```

Expected: the `sleep` command is still running. It did not die when Terminus disconnected. This proves tmux keeps processes alive across SSH drops.

Cancel the sleep with `Ctrl-c`.

### Phase 4: Start fork Inside tmux

**Goal:** Run the fork agent inside the persistent tmux session.

**Step 4.1:** Attach to the tmux session and start fork.

```bash
tmux attach -t fork
```

Then inside the session:

```bash
fork
```

Expected: fork's interactive TUI loads. It may take 2-3 seconds for the cold start (loading config, connecting to LLM provider, starting LSPs).

**Step 4.2:** Verify fork is functional.

Type a test prompt:

```
What model are you?
```

Expected: fork responds with the model name it's currently using.

**Step 4.3:** Test a disconnection mid-conversation.

While fork is running, close Terminus. Wait 30 seconds. Reopen Terminus. SSH back in. `tmux attach -t fork`.

Expected: fork is still running. The conversation is intact. The agent is still waiting for input. Nothing was lost.

### Phase 5: Set Up the tmux Layout (Optional but Recommended)

**Goal:** Have two tmux windows — one for fork, one for fork logs.

**Step 5.1:** Create the log window.

From inside the tmux session, create a second window:

`Ctrl-b` then `c`

This opens a new tmux window. In it, run:

```bash
fork logs --follow
```

**Step 5.2:** Switch between windows.

- Window 0 (fork agent): `Ctrl-b` then `0`
- Window 1 (fork logs): `Ctrl-b` then `1`

**Step 5.3:** Verify the layout.

Switch to window 0. fork should be there. Switch to window 1. Live logs should be streaming.

### Phase 6: Automate the Setup (Persistent Across Reboots)

**Goal:** tmux session and fork server start automatically when the Mac Mini boots.

**Step 6.1:** Create the tmux LaunchAgent.

This makes macOS recreate the tmux session on every boot.

Create the file `~/Library/LaunchAgents/com.douglas.tmux-fork.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.douglas.tmux-fork</string>
    <key>ProgramArguments</key>
    <array>
        <string>/opt/homebrew/bin/tmux</string>
        <string>new-session</string>
        <string>-d</string>
        <string>-s</string>
        <string>fork</string>
        <string>-c</string>
        <string>/Volumes/Storage/Floyd-Fork</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>StandardOutPath</key>
    <string>/tmp/tmux-fork-stdout.log</string>
    <key>StandardErrorPath</key>
    <string>/tmp/tmux-fork-stderr.log</string>
</dict>
</plist>
```

Load it:

```bash
launchctl load ~/Library/LaunchAgents/com.douglas.tmux-fork.plist
```

Verify:

```bash
launchctl list | grep tmux-fork
```

Expected: shows `com.douglas.tmux-fork` with a PID.

Note: tmux will fail silently if the session already exists. This is fine — the LaunchAgent handles the boot case; if Douglas has already created the session manually, the LaunchAgent's attempt to create a duplicate is harmless (tmux exits with an error, and macOS moves on).

**Step 6.2:** Create the fork server LaunchAgent.

This keeps fork running as a persistent daemon that restarts automatically if it crashes.

Create the file `~/Library/LaunchAgents/com.douglas.fork-server.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.douglas.fork-server</string>
    <key>ProgramArguments</key>
    <array>
        <string>/usr/local/bin/fork</string>
        <string>server</string>
        <string>--host</string>
        <string>unix:///tmp/fork.sock</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>/tmp/fork-server-stdout.log</string>
    <key>StandardErrorPath</key>
    <string>/tmp/fork-server-stderr.log</string>
</dict>
</plist>
```

Load it:

```bash
launchctl load ~/Library/LaunchAgents/com.douglas.fork-server.plist
```

Verify:

```bash
launchctl list | grep fork-server
ls -la /tmp/fork.sock
```

Expected: the socket file exists and the LaunchAgent is loaded.

**Step 6.3:** Test the full auto-start chain.

```bash
# Kill everything
tmux kill-session -t fork 2>/dev/null
launchctl unload ~/Library/LaunchAgents/com.douglas.tmux-fork.plist
launchctl unload ~/Library/LaunchAgents/com.douglas.fork-server.plist
```

Now reload:

```bash
launchctl load ~/Library/LaunchAgents/com.douglas.fork-server.plist
launchctl load ~/Library/LaunchAgents/com.douglas.tmux-fork.plist
```

Verify:

```bash
tmux ls                    # Should show "fork" session
ls -la /tmp/fork.sock      # Should show the socket file
```

**Step 6.4:** Configure Terminus auto-attach.

In Terminus on the iPhone, set the "Run after connect" or "Startup command" setting to:

```bash
tmux attach -t fork 2>/dev/null || tmux new -s fork -c /Volumes/Storage/Floyd-Fork
```

This means when Douglas opens Terminus and connects to the Mac Mini, it automatically attaches to the fork tmux session. If the session doesn't exist (first time, or after a manual kill), it creates one. One tap. Zero typing.

### Phase 7: Opening Mac Applications Remotely

**Goal:** Douglas can launch and control Mac Mini applications from his iPhone.

The `open` command on macOS launches applications. It works over SSH exactly the same as locally. The application appears on the Mac Mini's display (if it has one attached). Douglas can verify via screen sharing if needed, or just trust the command output.

**Common operations:**

```bash
# Open an application
open -a "Visual Studio Code"
open -a "Safari"
open -a "Terminal"
open -a "Xcode"

# Open a file in a specific application
open -a "Visual Studio Code" /Volumes/Storage/Floyd-Fork/main.go

# Open a URL in the default browser
open https://github.com/charmbracelet/crush

# Open a directory in Finder
open /Volumes/Storage/Floyd-Fork
```

**Having fork do it:**

Douglas can tell fork (inside tmux) to open applications as part of its workflow:

```
Open VS Code to the Floyd-Fork project, then run the test suite and show me which tests fail.
```

Fork will execute:

```bash
open -a "Visual Studio Code" /Volumes/Storage/Floyd-Fork
cd /Volumes/Storage/Floyd-Fork && go test ./...
```

Douglas sees the test output in Terminus. VS Code opens on the Mac Mini's screen.

**CLI tool operations Douglas can run remotely:**

```bash
# Build the fork binary
cd /Volumes/Storage/Floyd-Fork && go build ./...

# Run tests
cd /Volumes/Storage/Floyd-Fork && go test ./...

# Git operations
cd /Volumes/Storage/Floyd-Fork && git status
cd /Volumes/Storage/Floyd-Fork && git pull
cd /Volumes/Storage/Floyd-Fork && git log --oneline -10

# Homebrew
brew update && brew upgrade

# System info
df -h
top -l 1 | head -10
ps aux | grep fork
```

All of these work over SSH. All of these can also be delegated to fork.

---

## Troubleshooting Reference

The LLM guiding Douglas should use this table when something goes wrong. Each symptom maps to a single fix.

| Symptom | Cause | Fix |
|---------|-------|-----|
| Terminus says "Connection refused" | sshd not running on Mac Mini | System Settings → General → Sharing → Remote Login → On. Or: `sudo systemsetup -setremotelogin on` |
| Terminus says "Connection timed out" | Tailscale not connected on one or both devices | Open Tailscale app on iPhone, verify connected. On Mac Mini: `tailscale status`. Toggle off/on if needed. |
| Terminus says "Permission denied" | SSH key mismatch | Copy Terminus public key to Mac Mini: from Terminus, `cat ~/.ssh/id_rsa.pub` and append to Mac Mini's `~/.ssh/authorized_keys` |
| `tmux attach` says "no sessions" | Session was killed or never created | `tmux new -s fork -c /Volumes/Storage/Floyd-Fork` |
| `tmux attach` shows blank screen | fork crashed or exited | Press Enter. If prompt appears, restart fork: `fork`. If no prompt, the shell died — close the window and create a new session. |
| fork is frozen (no response) | LLM API timeout or agent loop stuck | `Ctrl-c` to interrupt. If that doesn't work, from another tmux window: `pkill -f "fork"` then restart. |
| fork says "no models available" | API keys not configured or expired | Check `~/.config/floyd/crush.json` for provider configs. Verify API keys in environment. Run `fork models` to check. |
| `/tmp/fork.sock` doesn't exist | fork server not running | `fork server --host unix:///tmp/fork.sock &` or check the LaunchAgent: `launchctl list | grep fork-server` |
| Mac Mini rebooted, everything gone | LaunchAgents not loaded | Verify plist files exist in `~/Library/LaunchAgents/` and are loaded: `launchctl load ~/Library/LaunchAgents/com.douglas.tmux-fork.plist` and `launchctl load ~/Library/LaunchAgents/com.douglas.fork-server.plist` |
| `tmux` command not found | PATH issue in LaunchAgent | The plist uses the full path `/opt/homebrew/bin/tmux` so this should not happen. If it does, verify tmux is installed: `which tmux` |
| Tailscale IP changed | Tailscale reassigned IP (rare) | Run `tailscale ip -4` on Mac Mini to get current IP. Update Terminus connection settings. |

---

## Verification Checklist

The LLM should walk Douglas through this checklist at the end to confirm everything works end-to-end.

```
[ ] 1. Tailscale: `tailscale status` shows both Mac Mini and iPhone online
[ ] 2. SSH: Terminus connects to 100.64.14.51 without errors
[ ] 3. tmux: `tmux ls` shows a session named "fork"
[ ] 4. tmux attach: `tmux attach -t fork` works from Terminus
[ ] 5. fork starts: `fork` loads the TUI inside tmux
[ ] 6. fork responds: a test prompt gets a response from the LLM
[ ] 7. Disconnection resilience: close Terminus, reopen, reattach — fork still running
[ ] 8. App launching: `open -a "Safari"` works over SSH
[ ] 9. LaunchAgent (tmux): loaded and will recreate session on reboot
[ ] 10. LaunchAgent (fork-server): loaded and keeps fork server alive
[ ] 11. Terminus auto-attach: opening Terminus connects and attaches in one tap
```

---

## Quick Reference (for Douglas's iPhone Notes)

```
TERMINUS → MAC MINI VIA TAILSCALE
═════════════════════════════════

Connect:      Open Terminus, tap Mac Mini (100.64.14.51)
Attach:       tmux attach -t fork
Detach:       Ctrl-b d
New window:   Ctrl-b c
Switch win:   Ctrl-b 0 / Ctrl-b 1
Kill session: tmux kill-session -t fork

START FORK
═══════════
Interactive:  fork
One-shot:     fork run "question"
With server:  CRUSH_CLIENT_SERVER=1 fork --host unix:///tmp/fork.sock

OPEN APPS
══════════
open -a "Visual Studio Code"
open -a "Safari"
open -a "Terminal"
open https://example.com

COMMON COMMANDS
═══════════════
fork run "status of tests?"
fork logs --tail 50
fork models
tmux ls

TROUBLESHOOTING
═══════════════
Ctrl-c                    Kill frozen fork
pkill -f fork             Force kill fork
fork server &             Restart server
tmux new -s fork          Recreate session
tailscale status          Check network
```

---

## Security Notes for the LLM

- The SSH connection uses key-based authentication, not passwords. This is secure.
- Tailscale encrypts all traffic end-to-end (WireGuard). The SSH connection is double-encrypted (SSH inside WireGuard).
- The `fork server` socket (`/tmp/fork.sock`) is only accessible to local users on the Mac Mini. It is not exposed to the network.
- The LaunchAgents run as Douglas's user, not root. They have Douglas's permissions, not elevated ones.
- Do NOT expose the fork server over TCP (`tcp://0.0.0.0:9090`) unless on a trusted network. The server has no authentication.
- Do NOT put API keys directly in `crush.json`. Use environment variable references (`$ANTHROPIC_API_KEY`).
- If Douglas wants to revoke iPhone access, remove the Terminus SSH key from `~/.ssh/authorized_keys` on the Mac Mini.
