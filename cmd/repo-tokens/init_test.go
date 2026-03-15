package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ehmo/repo-tokens/internal/config"
	"github.com/ehmo/repo-tokens/internal/detect"
	"gopkg.in/yaml.v3"
)

func TestConfigYAML_Roundtrip(t *testing.T) {
	tests := []struct {
		name     string
		projects []detect.Project
	}{
		{
			name: "single project",
			projects: []detect.Project{
				{Name: "backend", Path: ".", Preset: &detect.Preset{Name: "go"}},
			},
		},
		{
			name: "monorepo",
			projects: []detect.Project{
				{Name: "api", Path: "services/api", Preset: &detect.Preset{Name: "go"}},
				{Name: "web", Path: "apps/web", Preset: &detect.Preset{Name: "web"}},
			},
		},
		{
			name: "name with special chars",
			projects: []detect.Project{
				{Name: "my-app: v2", Path: "apps/my-app", Preset: &detect.Preset{Name: "python"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			yamlStr := configYAML(tt.projects)

			var cfg config.Config
			if err := yaml.Unmarshal([]byte(yamlStr), &cfg); err != nil {
				t.Fatalf("generated YAML failed to unmarshal: %v\nyaml:\n%s", err, yamlStr)
			}

			if cfg.ContextWindow != 200000 {
				t.Errorf("ContextWindow = %d, want 200000", cfg.ContextWindow)
			}
			if len(cfg.Projects) != len(tt.projects) {
				t.Fatalf("got %d projects, want %d", len(cfg.Projects), len(tt.projects))
			}
			for i, want := range tt.projects {
				got := cfg.Projects[i]
				if got.Name != want.Name {
					t.Errorf("project[%d].Name = %q, want %q", i, got.Name, want.Name)
				}
				if got.Path != want.Path {
					t.Errorf("project[%d].Path = %q, want %q", i, got.Path, want.Path)
				}
				if got.Type != want.Preset.Name {
					t.Errorf("project[%d].Type = %q, want %q", i, got.Type, want.Preset.Name)
				}
			}
		})
	}
}

func TestDefaultBranch_WorktreeGitFile(t *testing.T) {
	tests := []struct {
		name   string
		branch string // branch to create in refs/heads
	}{
		{"detects main via worktree", "main"},
		{"detects master via worktree", "master"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up a fake main repo .git directory.
			tmp := t.TempDir()
			mainGitDir := filepath.Join(tmp, "main-repo", ".git")
			refsDir := filepath.Join(mainGitDir, "refs", "heads")
			os.MkdirAll(refsDir, 0o755)
			os.WriteFile(filepath.Join(refsDir, tt.branch), []byte("abc123\n"), 0o644)

			// Set up worktree dir: .git/worktrees/wt
			wtGitDir := filepath.Join(mainGitDir, "worktrees", "wt")
			os.MkdirAll(wtGitDir, 0o755)
			os.WriteFile(filepath.Join(wtGitDir, "HEAD"), []byte("ref: refs/heads/feature\n"), 0o644)

			// The worktree checkout directory with a .git file.
			worktree := filepath.Join(tmp, "worktree-checkout")
			os.MkdirAll(worktree, 0o755)
			os.WriteFile(filepath.Join(worktree, ".git"),
				[]byte("gitdir: "+wtGitDir+"\n"), 0o644)

			got := defaultBranch(worktree)
			if got != tt.branch {
				t.Errorf("defaultBranch() = %q, want %q", got, tt.branch)
			}
		})
	}
}

func TestDefaultBranch_WorktreeGitFile_HEAD(t *testing.T) {
	// When neither main nor master exist, defaultBranch should fall back to
	// the worktree's own HEAD ref.
	tmp := t.TempDir()
	mainGitDir := filepath.Join(tmp, "main-repo", ".git")
	os.MkdirAll(filepath.Join(mainGitDir, "refs", "heads"), 0o755)

	wtGitDir := filepath.Join(mainGitDir, "worktrees", "wt")
	os.MkdirAll(wtGitDir, 0o755)
	os.WriteFile(filepath.Join(wtGitDir, "HEAD"), []byte("ref: refs/heads/develop\n"), 0o644)

	worktree := filepath.Join(tmp, "worktree-checkout")
	os.MkdirAll(worktree, 0o755)
	os.WriteFile(filepath.Join(worktree, ".git"),
		[]byte("gitdir: "+wtGitDir+"\n"), 0o644)

	got := defaultBranch(worktree)
	if got != "develop" {
		t.Errorf("defaultBranch() = %q, want %q", got, "develop")
	}
}
