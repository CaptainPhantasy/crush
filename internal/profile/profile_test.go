package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name    string
		yaml    string
		wantErr bool
		check   func(t *testing.T, p *Profile)
	}{
		{
			name: "valid minimal profile",
			yaml: `name: default
description: "Test profile"
data_dir: "~/.floyd-ff"
`,
			wantErr: false,
			check: func(t *testing.T, p *Profile) {
				if p.Name != "default" {
					t.Errorf("Name = %q, want %q", p.Name, "default")
				}
				if p.DataDir != "~/.floyd-ff" {
					t.Errorf("DataDir = %q, want %q", p.DataDir, "~/.floyd-ff")
				}
			},
		},
		{
			name: "valid full profile",
			yaml: `name: forensic
description: "Forensic analysis mode"
data_dir: "~/.floyd-forensic"
permission_mode: "strict"
model_shortcuts:
  glm: "5,47,47f"
replaces_binary: "floyd-forensic"
`,
			wantErr: false,
			check: func(t *testing.T, p *Profile) {
				if p.PermissionMode != "strict" {
					t.Errorf("PermissionMode = %q, want %q", p.PermissionMode, "strict")
				}
				if p.ModelShortcuts["glm"] != "5,47,47f" {
					t.Errorf("ModelShortcuts[glm] = %q", p.ModelShortcuts["glm"])
				}
			},
		},
		{
			name: "missing name",
			yaml: `description: "No name"
data_dir: "~/.floyd-test"
`,
			wantErr: true,
		},
		{
			name: "missing data_dir",
			yaml: `name: test
description: "No data dir"
`,
			wantErr: true,
		},
		{
			name: "relative data_dir",
			yaml: `name: test
description: "Relative path"
data_dir: "relative/path"
`,
			wantErr: true,
		},
		{
			name: "invalid permission_mode",
			yaml: `name: test
description: "Bad perm"
data_dir: "~/.floyd-test"
permission_mode: "wildwest"
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, tt.name+".yaml")
			if err := os.WriteFile(path, []byte(tt.yaml), 0o644); err != nil {
				t.Fatal(err)
			}

			p, err := Load(path)
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil && tt.check != nil {
				tt.check(t, p)
			}
		})
	}
}

func TestResolvedDataDir(t *testing.T) {
	p := &Profile{DataDir: "~/test"}
	resolved := p.ResolvedDataDir()
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, "test")
	if resolved != want {
		t.Errorf("ResolvedDataDir() = %q, want %q", resolved, want)
	}

	p2 := &Profile{DataDir: "/absolute/path"}
	if p2.ResolvedDataDir() != "/absolute/path" {
		t.Errorf("Absolute path should be unchanged")
	}
}

func TestLoadByName(t *testing.T) {
	// Create a temp profile dir
	dir := t.TempDir()
	yaml := `name: test-profile
description: "Found by name"
data_dir: "~/.floyd-test"
`
	if err := os.WriteFile(filepath.Join(dir, "test-profile.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}

	p, err := Load(filepath.Join(dir, "test-profile.yaml"))
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if p.Name != "test-profile" {
		t.Errorf("Name = %q, want %q", p.Name, "test-profile")
	}
}

func TestProfileNameValidation(t *testing.T) {
	invalidNames := []string{"UPPER", "has space", "has.dot", "has/slash"}
	for _, name := range invalidNames {
		_, err := LoadByName(name)
		if err == nil {
			t.Errorf("LoadByName(%q) should fail, got nil", name)
		}
	}
}

func TestListAvailable(t *testing.T) {

	t.Run("finds profiles from both search paths", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		t.Chdir(dir)

		// Create ~/.floyd/profiles/ with two profiles
		homeProfiles := filepath.Join(dir, ".floyd", "profiles")
		if err := os.MkdirAll(homeProfiles, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(homeProfiles, "alpha.yaml"), []byte(`name: alpha
description: "First"
data_dir: "~/alpha"
`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(homeProfiles, "beta.yaml"), []byte(`name: beta
description: "Second"
data_dir: "~/beta"
`), 0o644); err != nil {
			t.Fatal(err)
		}

		// Create ./profiles/ with one unique and one duplicate
		cwdProfiles := filepath.Join(dir, "profiles")
		if err := os.MkdirAll(cwdProfiles, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cwdProfiles, "beta.yaml"), []byte(`name: beta
description: "Duplicate"
data_dir: "~/beta"
`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cwdProfiles, "gamma.yaml"), []byte(`name: gamma
description: "Third"
data_dir: "~/gamma"
`), 0o644); err != nil {
			t.Fatal(err)
		}

		names, err := ListAvailable()
		if err != nil {
			t.Fatalf("ListAvailable() unexpected error: %v", err)
		}

		// Should have alpha, beta, gamma (beta deduplicated)
		if len(names) != 3 {
			t.Errorf("ListAvailable() returned %d names, want 3: %v", len(names), names)
		}

		seen := make(map[string]bool)
		for _, n := range names {
			if seen[n] {
				t.Errorf("duplicate name %q in results", n)
			}
			seen[n] = true
		}
		for _, want := range []string{"alpha", "beta", "gamma"} {
			if !seen[want] {
				t.Errorf("missing expected profile %q", want)
			}
		}
	})

	t.Run("filters non-yaml files", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		t.Chdir(dir)

		cwdProfiles := filepath.Join(dir, "profiles")
		if err := os.MkdirAll(cwdProfiles, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cwdProfiles, "valid.yaml"), []byte(`name: valid
description: "OK"
data_dir: "~/ok"
`), 0o644); err != nil {
			t.Fatal(err)
		}
		// Non-yaml files and directories should be ignored
		if err := os.WriteFile(filepath.Join(cwdProfiles, "notes.txt"), []byte("not a profile"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(cwdProfiles, "subdir"), 0o755); err != nil {
			t.Fatal(err)
		}

		names, err := ListAvailable()
		if err != nil {
			t.Fatalf("ListAvailable() unexpected error: %v", err)
		}
		if len(names) != 1 || names[0] != "valid" {
			t.Errorf("ListAvailable() = %v, want [valid]", names)
		}
	})

	t.Run("returns empty when no profiles", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		t.Chdir(dir)

		names, err := ListAvailable()
		if err != nil {
			t.Fatalf("ListAvailable() unexpected error: %v", err)
		}
		if len(names) != 0 {
			t.Errorf("ListAvailable() = %v, want []", names)
		}
	})
}

func TestLoadByName_SearchPaths(t *testing.T) {

	t.Run("finds profile in home directory", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		t.Chdir(dir)

		homeProfiles := filepath.Join(dir, ".floyd", "profiles")
		if err := os.MkdirAll(homeProfiles, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(homeProfiles, "home-only.yaml"), []byte(`name: home-only
description: "From home"
data_dir: "~/.floyd-home"
`), 0o644); err != nil {
			t.Fatal(err)
		}

		p, err := LoadByName("home-only")
		if err != nil {
			t.Fatalf("LoadByName() unexpected error: %v", err)
		}
		if p.Name != "home-only" {
			t.Errorf("Name = %q, want %q", p.Name, "home-only")
		}
	})

	t.Run("finds profile in cwd profiles dir", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		t.Chdir(dir)

		cwdProfiles := filepath.Join(dir, "profiles")
		if err := os.MkdirAll(cwdProfiles, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cwdProfiles, "cwd-only.yaml"), []byte(`name: cwd-only
description: "From cwd"
data_dir: "~/.floyd-cwd"
`), 0o644); err != nil {
			t.Fatal(err)
		}

		p, err := LoadByName("cwd-only")
		if err != nil {
			t.Fatalf("LoadByName() unexpected error: %v", err)
		}
		if p.Name != "cwd-only" {
			t.Errorf("Name = %q, want %q", p.Name, "cwd-only")
		}
	})

	t.Run("prefers home over cwd when duplicate", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		t.Chdir(dir)

		// Home version
		homeProfiles := filepath.Join(dir, ".floyd", "profiles")
		if err := os.MkdirAll(homeProfiles, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(homeProfiles, "dup.yaml"), []byte(`name: dup
description: "Home version"
data_dir: "~/home"
`), 0o644); err != nil {
			t.Fatal(err)
		}

		// CWD version (different description to detect which was loaded)
		cwdProfiles := filepath.Join(dir, "profiles")
		if err := os.MkdirAll(cwdProfiles, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cwdProfiles, "dup.yaml"), []byte(`name: dup
description: "CWD version"
data_dir: "~/cwd"
`), 0o644); err != nil {
			t.Fatal(err)
		}

		p, err := LoadByName("dup")
		if err != nil {
			t.Fatalf("LoadByName() unexpected error: %v", err)
		}
		// Home is searched first, should get the home version
		if p.Description != "Home version" {
			t.Errorf("Description = %q, want %q (home version should be loaded first)", p.Description, "Home version")
		}
	})

	t.Run("not found error", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		t.Chdir(dir)

		_, err := LoadByName("nonexistent")
		if err == nil {
			t.Fatal("LoadByName() should fail for nonexistent profile")
		}
	})
}

func TestValidate_EdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("valid permission_mode values", func(t *testing.T) {
		t.Parallel()
		for _, mode := range []string{"auto", "confirm", "strict"} {
			p := &Profile{Name: "test", Description: "test", DataDir: "~/test", PermissionMode: mode}
			if err := p.Validate(); err != nil {
				t.Errorf("Validate() with permission_mode=%q: unexpected error: %v", mode, err)
			}
		}
	})

	t.Run("empty permission_mode is valid", func(t *testing.T) {
		t.Parallel()
		p := &Profile{Name: "test", Description: "test", DataDir: "/abs/path"}
		if err := p.Validate(); err != nil {
			t.Errorf("Validate() with empty permission_mode: unexpected error: %v", err)
		}
	})

	t.Run("invalid permission_mode", func(t *testing.T) {
		t.Parallel()
		p := &Profile{Name: "test", Description: "test", DataDir: "/abs", PermissionMode: "wildwest"}
		if err := p.Validate(); err == nil {
			t.Fatal("Validate() should fail for invalid permission_mode")
		}
	})
}
