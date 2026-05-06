// Package main is the entry point for the Floyd CLI.
//
//	@title			Floyd API
//	@version		1.0
//	@description	Floyd is a terminal-based AI coding assistant. This API is served over a Unix socket (or Windows named pipe) and provides programmatic access to workspaces, sessions, agents, LSP, MCP, and more.
//	@contact.name	Charm
//	@contact.url	https://charm.sh
//	@license.name	MIT
//	@license.url	https://github.com/charmbracelet/crush/blob/main/LICENSE
//	@BasePath		/v1
package main

import (
	"log/slog"
	"net/http"
	"net/http/pprof"
	"os"

	"github.com/charmbracelet/crush/internal/cmd"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	// FLOYD_PROFILE enables Go runtime profiling via pprof.
	// Set to any non-empty value (e.g. "1", "true", "yes") to start.
	// The server binds to localhost:6060 and exposes standard pprof
	// endpoints: /debug/pprof/{heap,goroutine,profile,trace,...}.
	//
	// SECURITY: Only enable in development. The pprof endpoint exposes
	// memory layout, goroutine stacks, and CPU profiles that could leak
	// sensitive data. Never set FLOYD_PROFILE in production.
	if os.Getenv("FLOYD_PROFILE") != "" {
		go func() {
			// Register pprof handlers explicitly (avoid blank import which
			// triggers macOS malloc stack logging diagnostics in the TUI).
			mux := http.NewServeMux()
			mux.HandleFunc("/debug/pprof/", pprof.Index)
			mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
			mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
			mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
			mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
			slog.Info("Serving pprof at localhost:6060")
			if httpErr := http.ListenAndServe("localhost:6060", mux); httpErr != nil {
				slog.Error("Failed to pprof listen", "error", httpErr)
			}
		}()
	}

	cmd.Execute()
}
