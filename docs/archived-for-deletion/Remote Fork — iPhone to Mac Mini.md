# Remote Fork — iPhone to Mac Mini via Terminus + Tailscale

> Douglas's guide to running `fork` from his iPhone using Terminus, Tailscale, and tmux.
> No new software needed. Everything is already on the machine.

---

## What Douglas Already Has

| Piece | Status | Detail |
|-------|--------|--------|
| Mac Mini | `douglass-mac-mini-1` | Tailscale IP `100.64.14.51` |
| iPhone | `hnic-iphone` | Tailscale IP `100.127.69.21`, Terminus installed |
| Tailscale | Connected | Both devices online, same tailnet |
| SSH keys | Set up | 3 keys in `~/.ssh/authorized_keys` |
| tmux | 3.6a | Installed at `/opt/homebrew/bin/tmux` |
| fork | Built | `/usr/local/bin/fork`, models confirmed working |

---

## The Architecture

```
┌─────────────┐         Tailscale          ┌──────────────────────┐
│   iPhone    │       encrypted wire       │    Mac Mini          │
│             │                            │                      │
│  Terminus   │ ──── SSH (port 22) ────►  │  sshd                │
│  app        │                            │    │                 │
│             │                            │    └── tmux session   │
│             │                            │         │            │
│             │                            │         └── fork     │
│             │                            │              │       │
│             │                            │              └── LLM │
└─────────────┘                            └──────────────────────┘
```

No port forwarding. No public IPs. No firewall rules. Tailscale handles all networking. SSH handles authentication and encryption. tmux keeps fork alive when Terminus disconnects (which happens constantly on iOS — phone calls, app switching, screen lock).

---

## Step 1: Start a Persistent tmux Session on the Mac Mini

Do this once. The session survives disconnections, reboots (if using tmux-resurrect), and iOS app kills.

From any terminal on the Mac Mini (or via Terminus):

```bash
tmux new-session -d -s fork -c /Volumes/Storage/Floyd-Fork
```

This creates a detached tmux session named `fork` rooted in the Floyd-Fork project directory. `-d` means "don't attach" — it runs in the background.

To verify it exists:

```bash
tmux ls
```

Should show:

```
fork: 1 windows (created ...)
```

---

## Step 2: Connect from iPhone via Terminus

In Terminus on the iPhone:

**Host:** `100.64.14.51` (or `douglass-mac-mini-1` if Tailscale MagicDNS is working)
**Username:** `douglastalley`
**Port:** `22`
**Auth:** SSH key (already configured)

Once connected, attach to the tmux session:

```bash
tmux attach -t fork
```

Now Douglas is looking at the same terminal he'd see on the Mac Mini. If fork is already running in that session, he picks up mid-conversation. If not, he starts it:

```bash
fork
```

---

## Step 3: The Disconnection Problem (And Why tmux Solves It)

iOS kills Terminus constantly:

- Incoming phone call → Terminus suspends → SSH drops
- Switch to Messages app for 30 seconds → SSH drops
- Screen locks → SSH drops
- Cell tower handoff → SSH drops

Without tmux, every disconnect kills fork. The agent loses context. The session ends. Douglas has to start over.

With tmux, the fork process keeps running on the Mac Mini. When Terminus reconnects:

```bash
tmux attach -t fork
```

Douglas is back exactly where he left off. The agent kept working. The conversation continued. Nothing was lost.

---

## Step 4: Running Fork Inside tmux

### Starting fork

Attach to the tmux session, then:

```bash
fork
```

Interactive mode. Douglas types prompts. Fork does work. All the normal behavior.

### Starting fork in server mode

For the best remote experience, run fork as a persistent server:

```bash
fork server --host unix:///tmp/fork.sock &
```

Then in the same tmux window (or a new one):

```bash
CRUSH_CLIENT_SERVER=1 fork --host unix:///tmp/fork.sock
```

The server stays alive in the background. If the client disconnects (SSH drop), the server keeps running. Next time Douglas connects, the agent is still warm.

### Running a quick one-shot from the phone

```bash
fork run "What's the status of the Floyd-Fork tests?"
```

Non-interactive. Gets the answer, exits. Good for quick check-ins from the phone.

---

## Step 5: tmux Commands Douglas Needs on the iPhone

Terminus has a built-in tmux control bar, but if Douglas prefers the keyboard:

| Action | Command | When |
|--------|---------|------|
| Create session | `tmux new -s fork` | First time |
| Attach to session | `tmux attach -t fork` | Every reconnection |
| Detach (safe exit) | `Ctrl-b` then `d` | Leaving without killing fork |
| New window | `Ctrl-b` then `c` | Running fork in one pane, logs in another |
| Switch window | `Ctrl-b` then `0`/`1`/`2` | Jump between windows |
| Split horizontal | `Ctrl-b` then `%` | Side by side |
| Split vertical | `Ctrl-b` then `"` | Top/bottom |
| Kill session | `tmux kill-session -t fork` | When done for real |
| List sessions | `tmux ls` | Check what's running |

### The tmux Layout Douglas Wants

Two windows in the `fork` session:

**Window 0: fork interactive**
```
┌─────────────────────────────┐
│  fork                       │
│  > Fix the test failures    │
│  > Done. 3 files edited.    │
│  > Run the tests again      │
│                             │
└─────────────────────────────┘
```

**Window 1: fork logs**
```
┌─────────────────────────────┐
│  fork logs --follow         │
│  12:04:01 tool: edit ...    │
│  12:04:02 llm: response ... │
│  12:04:03 tool: bash ...    │
│                             │
└─────────────────────────────┘
```

Setup script:

```bash
tmux new-session -d -s fork -c /Volumes/Storage/Floyd-Fork
tmux new-window -t fork:1 -c /Volumes/Storage/Floyd-Fork
tmux send-keys -t fork:0 'fork' C-m
tmux send-keys -t fork:1 'fork logs --follow' C-m
```

Now Douglas switches between `Ctrl-b 0` (agent) and `Ctrl-b 1` (logs).

---

## Step 6: Opening Mac Applications from the iPhone

Douglas wants to open apps on the Mac Mini from his iPhone. SSH + the `open` command handles this.

### Opening an app

```bash
open -a "Visual Studio Code"
open -a "Safari"
open -a "Terminal"
```

The app launches on the Mac Mini's screen. Douglas can see it if he's screen-sharing, or he can let fork interact with it via CLI tools.

### Opening a file in an app

```bash
open -a "Visual Studio Code" /Volumes/Storage/Floyd-Fork/main.go
```

### Opening a URL

```bash
open https://github.com/charmbracelet/crush
```

Opens in the default browser on the Mac Mini.

### Running CLI tools that interact with GUI apps

```bash
# Xcode build
xcodebuild -project MyApp.xcodeproj -scheme MyApp build

# Swift package
swift build

# Open Simulator
open -a Simulator
xcrun simctl boot "iPhone 16"

# Homebrew
brew update && brew upgrade

# Git operations
cd /Volumes/Storage/Floyd-Fork && git pull && go build ./...
```

### Having fork do it

Douglas doesn't need to type these himself. He tells fork:

```
Open VS Code to the Floyd-Fork project, then run the tests and show me the results
```

Fork runs:
```bash
open -a "Visual Studio Code" /Volumes/Storage/Floyd-Fork
cd /Volumes/Storage/Floyd-Fork && go test ./...
```

Both happen on the Mac Mini. Douglas sees the output in Terminus.

---

## Step 7: The Complete iPhone Workflow

### Morning — Starting Work from the Coffee Shop

1. Open Terminus on iPhone
2. Tap the Mac Mini connection (Tailscale auto-connects)
3. `tmux attach -t fork`
4. Fork is already running from last night (if the Mac Mini stayed on)
5. Or start fresh: `fork`
6. Type: "Pull the latest changes and run the test suite"
7. Fork does it. Douglas reads the results.
8. Detach: `Ctrl-b` then `d`
9. Close Terminus. Go about the day.

### Midday — Quick Check-In

1. Open Terminus
2. `tmux attach -t fork`
3. "What's the status of the failing tests?"
4. Fork tells him.
5. Detach. Close Terminus.

### Evening — Real Work Session

1. Open Terminus
2. `tmux attach -t fork`
3. "Start the fork server, then run a full benchmark against the new noise scoring"
4. Fork starts the server, runs benchmarks, reports results
5. Douglas reviews, gives follow-up instructions
6. When done, leave fork running in tmux for tomorrow

### Late Night — Something Broke

1. Notification on phone: CI failed
2. Open Terminus
3. `tmux attach -t fork`
4. `fork run "The CI is failing with this error: <paste>. Fix it."`
5. Fork fixes it, pushes the commit
6. Go back to sleep

---

## Step 8: Making It Bulletproof

### Auto-restart tmux on reboot

Create `~/Library/LaunchAgents/com.douglas.tmux-fork.plist`:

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

Now if the Mac Mini restarts, the tmux session recreates automatically.

### Keep fork server running persistently

Create `~/Library/LaunchAgents/com.douglas.fork-server.plist`:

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

`KeepAlive: true` means if fork server crashes, macOS restarts it immediately. Douglas's iPhone client always has something to connect to.

### Terminus quick-connect script

In Terminus, set the "Run after connect" snippet to:

```bash
tmux attach -t fork 2>/dev/null || tmux new -s fork -c /Volumes/Storage/Floyd-Fork
```

This attaches to the existing session if it exists, or creates a new one. One tap to connect. No typing.

---

## Troubleshooting from the iPhone

### "Connection refused" in Terminus

```bash
# SSH not running? Check from another device or the Mac Mini itself:
sudo systemsetup -setremotelogin on
```

### "tmux: no sessions"

Session died (Mac Mini rebooted without the LaunchAgent). Recreate:

```bash
tmux new -s fork -c /Volumes/Storage/Floyd-Fork
```

### Fork is frozen

```bash
# Kill it and restart
Ctrl-c
fork
```

Or from another tmux window:

```bash
tmux send-keys -t fork:0 C-c
tmux send-keys -t fork:0 'fork' C-m
```

### Tailscale is down on the iPhone

Open the Tailscale app. Toggle it off and on. Wait 5 seconds. Retry Terminus.

### "Fork server not responding"

```bash
# Check if the socket exists
ls -la /tmp/fork.sock

# Kill and restart
pkill -f "fork server"
fork server --host unix:///tmp/fork.sock &
```

---

## The One-Page Cheat Sheet for Douglas's iPhone Notes App

```
TERMINUS → MAC MINI VIA TAILSCALE
═════════════════════════════════

Connect:    Open Terminus, tap Mac Mini
Attach:     tmux attach -t fork
Detach:     Ctrl-b d
New window: Ctrl-b c
Switch:     Ctrl-b 0/1/2

START FORK
═══════════
Interactive:  fork
One-shot:     fork run "question"
With server:  fork --host unix:///tmp/fork.sock

OPEN APPS
══════════
open -a "Visual Studio Code"
open -a "Safari"
open https://example.com

COMMON COMMANDS
═══════════════
fork run "status of tests?"
fork logs --tail 50
tmux ls
tmux kill-session -t fork

IF BROKEN
═════════
Ctrl-c (kill frozen fork)
pkill -f "fork server"
fork server --host unix:///tmp/fork.sock &
tmux new -s fork -c /Volumes/Storage/Floyd-Fork
```
