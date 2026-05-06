// Package profile loads Floyd harness profile configurations from YAML files.
//
// A profile encodes the behavioral differences between former harness binaries
// (floyd-ff-real, floyd-10x, etc.). All binaries are compiled from identical source
// code; the profile determines which data directory to use and optional overrides.
package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Profile represents a single Floyd harness profile configuration.
type Profile struct {
	// Required fields
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	DataDir     string `yaml:"data_dir"`

	// Migration tracking
	ReplacesBinary    string `yaml:"replaces_binary"`
	ReplacesSizeBytes int64  `yaml:"replaces_size_bytes"`
	ReplacesBuildDate string `yaml:"replaces_build_date"`

	// Optional overrides
	PermissionMode string                    `yaml:"permission_mode,omitempty"`
	ModelShortcuts map[string]string         `yaml:"model_shortcuts,omitempty"`
	DefaultModel   *DefaultModelConfig       `yaml:"default_model,omitempty"`
	Guardrails     *GuardrailsConfig         `yaml:"guardrails,omitempty"`
	Context        *ContextConfig            `yaml:"context,omitempty"`
	MCPOverride    map[string]MCPOverrideCfg `yaml:"mcp_override,omitempty"`
}

// DefaultModelConfig overrides the model selection for this profile.
type DefaultModelConfig struct {
	Provider        string `yaml:"provider"`
	Model           string `yaml:"model"`
	ReasoningEffort string `yaml:"reasoning_effort,omitempty"`
	Think           bool   `yaml:"think,omitempty"`
}

// GuardrailsConfig controls tool permission behavior.
type GuardrailsConfig struct {
	BlockedCommands   []string `yaml:"blocked_commands,omitempty"`
	ConfirmCommands   []string `yaml:"confirm_commands,omitempty"`
	ReadOnlyPaths     []string `yaml:"read_only_paths,omitempty"`
	ConfirmWritePaths []string `yaml:"confirm_write_paths,omitempty"`
}

// ContextConfig overrides context window behavior.
type ContextConfig struct {
	MaxTokens           int64   `yaml:"max_tokens,omitempty"`
	CompactionThreshold float64 `yaml:"compaction_threshold,omitempty"`
}

// MCPOverrideCfg enables/disables or overrides an MCP server for this profile.
type MCPOverrideCfg struct {
	Disabled bool `yaml:"disabled,omitempty"`
}

// Validate checks that required fields are present and valid.
func (p *Profile) Validate() error {
	if p.Name == "" {
		return fmt.Errorf("profile: name is required")
	}
	if p.Description == "" {
		return fmt.Errorf("profile: description is required")
	}
	if p.DataDir == "" {
		return fmt.Errorf("profile: data_dir is required")
	}
	if !strings.HasPrefix(p.DataDir, "/") && !strings.HasPrefix(p.DataDir, "~/") {
		return fmt.Errorf("profile: data_dir must be absolute or start with ~/: %q", p.DataDir)
	}
	if p.PermissionMode != "" {
		switch p.PermissionMode {
		case "auto", "confirm", "strict":
			// valid
		default:
			return fmt.Errorf("profile: permission_mode must be auto, confirm, or strict: %q", p.PermissionMode)
		}
	}
	return nil
}

// ResolvedDataDir expands ~ to the home directory.
func (p *Profile) ResolvedDataDir() string {
	if strings.HasPrefix(p.DataDir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p.DataDir
		}
		return filepath.Join(home, p.DataDir[2:])
	}
	return p.DataDir
}

// Load reads a profile from a YAML file and validates it.
func Load(path string) (*Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("profile: failed to read %s: %w", path, err)
	}

	var p Profile
	if err := yaml.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("profile: failed to parse %s: %w", path, err)
	}

	if err := p.Validate(); err != nil {
		return nil, err
	}

	return &p, nil
}

// LoadByName loads a profile by name from the default profile directory.
// Profile directory order: ~/.floyd/profiles/, then ./profiles/
func LoadByName(name string) (*Profile, error) {
	if name == "" {
		return nil, fmt.Errorf("profile: name cannot be empty")
	}

	// Sanitize name — only allow alphanumeric, hyphens, underscores
	for _, r := range name {
		if !isProfileNameRune(r) {
			return nil, fmt.Errorf("profile: invalid character in name %q: %c", name, r)
		}
	}

	filename := name + ".yaml"

	// Search paths in priority order
	home, _ := os.UserHomeDir()
	searchPaths := []string{
		filepath.Join(home, ".floyd", "profiles", filename),
		filepath.Join("profiles", filename),
	}

	for _, p := range searchPaths {
		if _, err := os.Stat(p); err == nil {
			return Load(p)
		}
	}

	return nil, fmt.Errorf("profile: %q not found (searched %v)", name, searchPaths)
}

// ListAvailable returns names of all profiles found in search paths.
func ListAvailable() ([]string, error) {
	home, _ := os.UserHomeDir()
	searchDirs := []string{
		filepath.Join(home, ".floyd", "profiles"),
		"profiles",
	}

	seen := make(map[string]bool)
	var names []string

	for _, dir := range searchDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
				continue
			}
			name := strings.TrimSuffix(e.Name(), ".yaml")
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}

	return names, nil
}

func isProfileNameRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_'
}
