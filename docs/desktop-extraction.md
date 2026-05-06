# FloydDesktopWeb-v2 Component Extraction

**Source**: `/Volumes/Storage/FloydDesktopWeb-v2/`
**Date**: 2026-04-25

## Architecture Overview

FloydDesktopWeb-v2 is a full-stack Electron application:

```
electron/main.js    → Electron main process (spawns Node backend, creates BrowserWindow)
electron/preload.js → Secure IPC bridge (contextBridge → electronAPI)
server/index.ts     → Express backend (API server, LLM proxy)
src/                → React frontend (Vite, Radix UI, Tailwind)
```

## Extracted Components

### 1. Electron Shell (REUSED with modifications)

**Source**: `electron/main.js` (173 lines)

The Electron main process does:
- Spawns a child process (Node server) and auto-restarts on crash
- Creates a BrowserWindow (1400x900, `#0f172a` background, hidden titlebar)
- Handles macOS lifecycle (keep running on window-all-closed)
- IPC handlers: `get-app-version`, `get-platform`, `get-app-path`, `is-packaged`, `get-locale`, `open-external`
- Dev mode: loads from Vite dev server (localhost:5173)
- Prod mode: loads built dist/index.html

**Modification for unified binary**: Replace `spawn('node', [serverPath])` with `spawn('floyd', ['--profile', profileName, 'serve'])`.

### 2. Preload Bridge (REUSED as-is)

**Source**: `electron/preload.js` (30 lines)

Exposes `window.electronAPI` with:
- `getAppVersion()`, `getPlatform()`, `getAppPath()`, `isPackaged()`, `getLocale()`
- `openExternal(url)`
- `platform`, `isMac`, `isWindows`, `isLinux`
- `versions` (Electron/Chrome/Node versions)

**No modifications needed** — this is a generic Electron API bridge.

### 3. Backend Server (REPLACED by Go binary)

**Source**: `server/index.ts` — Express server with LLM SDK integrations, WebSocket

**Replaced by**: The unified `floyd` Go binary with `--profile` flag. The Go binary already has MCP server support via the bridge protocol (`internal/bridge/`).

### 4. React Frontend (DEFERRED)

The React frontend (Vite + Radix UI + Tailwind) is a full chat interface. Extracting it into the unified binary is out of scope for this phase — the minimal shell uses a simpler HTML page.

## New Unified Architecture

```
Floyd-Fork/
├── desktop/
│   ├── main.js        ← Modified from FloydDesktopWeb-v2 (spawns floyd binary)
│   ├── preload.js     ← Copied from FloydDesktopWeb-v2 (unchanged)
│   ├── index.html     ← Minimal UI for Phase 4
│   └── package.json   ← Electron dependency
├── internal/
│   ├── bridge/        ← JSON-RPC 2.0 bridge (already built)
│   ├── cmd/
│   │   ├── root.go    ← --profile flag (already built)
│   │   └── desktop.go ← `floyd desktop` subcommand (NEW)
│   └── profile/       ← Profile loading (already built)
└── profiles/          ← 8 YAML profiles (already built)
```

## Key Decision

The Node.js Express server is **replaced entirely** by the Go binary. The Electron shell becomes a thin wrapper that:
1. Spawns `floyd --profile <name> serve` as a child process
2. Provides the desktop window chrome
3. Communicates with the Go backend via the existing JSON-RPC bridge protocol
