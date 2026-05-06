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
