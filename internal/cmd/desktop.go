package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
)

var desktopCmd = &cobra.Command{
	Use:   "desktop",
	Short: "Launch Floyd Desktop (Electron shell)",
	Long: `Launch the Floyd Desktop application.

Spawns an Electron window connected to the Floyd backend via the
currently selected profile. Equivalent to running the old FloydDesktopWeb-v2
but backed by the unified Go binary.`,
	RunE: runDesktop,
}

func init() {
	desktopCmd.Flags().Bool("verbose", false, "Show Electron debug output")
}

func runDesktop(cmd *cobra.Command, args []string) error {
	profileName, _ := cmd.Flags().GetString("profile")
	if profileName == "" {
		profileName = "default"
	}
	verbose, _ := cmd.Flags().GetBool("verbose")

	electronPath, err := findElectron()
	if err != nil {
		return fmt.Errorf("desktop: %w", err)
	}

	// Resolve the desktop/ directory (contains main.js, preload.js, index.html)
	desktopDir := findDesktopDir()
	if desktopDir == "" {
		return fmt.Errorf("desktop: cannot find desktop/ directory with main.js")
	}

	fmt.Fprintf(os.Stderr, "Starting Floyd Desktop (profile: %s)\n", profileName)
	if verbose {
		fmt.Fprintf(os.Stderr, "  Electron: %s\n", electronPath)
		fmt.Fprintf(os.Stderr, "  Desktop dir: %s\n", desktopDir)
	}

	electronCmd := exec.Command(electronPath, desktopDir)
	electronCmd.Env = append(os.Environ(),
		fmt.Sprintf("FLOYD_PROFILE=%s", profileName),
		"FLOYD_DESKTOP_MODE=electron",
	)
	electronCmd.Stdout = os.Stdout
	electronCmd.Stderr = os.Stderr

	if err := electronCmd.Run(); err != nil {
		return fmt.Errorf("desktop: electron exited: %w", err)
	}
	return nil
}

// findElectron locates the Electron binary in order:
// 1. FLOYD_ELECTRON_BIN env var
// 2. FloydDesktopWeb-v2 node_modules
// 3. Local desktop/node_modules
func findElectron() (string, error) {
	// 1. Explicit override
	if p := os.Getenv("FLOYD_ELECTRON_BIN"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}

	// 2. FloydDesktopWeb-v2 (known location on this machine)
	candidates := []string{
		"/Volumes/Storage/FloydDesktopWeb-v2/node_modules/electron/dist/Electron.app/Contents/MacOS/Electron",
	}

	// 3. Local desktop/node_modules
	if exe, _ := os.Executable(); exe != "" {
		localElectron := filepath.Join(filepath.Dir(exe), "..", "desktop", "node_modules", "electron", "dist", "Electron.app", "Contents", "MacOS", "Electron")
		candidates = append(candidates, localElectron)
	}

	if runtime.GOOS == "linux" {
		candidates = append(candidates,
			"/usr/bin/electron",
			"/usr/local/bin/electron",
			"node_modules/.bin/electron",
		)
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}

	// 4. Try npx
	if p, err := exec.LookPath("npx"); err == nil {
		return p, nil
	}

	return "", fmt.Errorf("electron binary not found; set FLOYD_ELECTRON_BIN or install electron in desktop/")
}

// findDesktopDir locates the desktop/ directory containing main.js.
func findDesktopDir() string {
	// Relative to executable
	if exe, err := os.Executable(); err == nil {
		candidates := []string{
			filepath.Join(filepath.Dir(exe), "..", "desktop"),
			filepath.Join(filepath.Dir(exe), "desktop"),
		}
		for _, c := range candidates {
			if _, err := os.Stat(filepath.Join(c, "main.js")); err == nil {
				abs, _ := filepath.Abs(c)
				return abs
			}
		}
	}

	// Relative to working directory
	if _, err := os.Stat("desktop/main.js"); err == nil {
		abs, _ := filepath.Abs("desktop")
		return abs
	}

	// Relative to repo root (go up from internal/cmd)
	cwd, _ := os.Getwd()
	for dir := cwd; dir != "/"; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "desktop", "main.js")); err == nil {
			return filepath.Join(dir, "desktop")
		}
	}

	return ""
}
