package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_NoFile(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg != nil {
		t.Error("expected nil config when file doesn't exist")
	}
}

func TestLoad_BasicConfig(t *testing.T) {
	dir := t.TempDir()
	yaml := `context-window: 128000
encoding: o200k_base
`
	os.WriteFile(filepath.Join(dir, ".repo-tokens.yml"), []byte(yaml), 0o644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}
	if cfg.ContextWindow != 128000 {
		t.Errorf("expected context-window 128000, got %d", cfg.ContextWindow)
	}
	if cfg.Encoding != "o200k_base" {
		t.Errorf("expected encoding o200k_base, got %s", cfg.Encoding)
	}
}

func TestLoad_DefaultEncoding(t *testing.T) {
	dir := t.TempDir()
	yaml := `context-window: 100000
`
	os.WriteFile(filepath.Join(dir, ".repo-tokens.yml"), []byte(yaml), 0o644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Encoding != "cl100k_base" {
		t.Errorf("expected default encoding cl100k_base, got %s", cfg.Encoding)
	}
}

func TestLoad_ZeroContextWindow(t *testing.T) {
	dir := t.TempDir()
	yaml := `encoding: cl100k_base
`
	os.WriteFile(filepath.Join(dir, ".repo-tokens.yml"), []byte(yaml), 0o644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.ContextWindow != 0 {
		t.Errorf("expected context-window 0 (not defaulted), got %d", cfg.ContextWindow)
	}
}

func TestLoad_WithProjects(t *testing.T) {
	dir := t.TempDir()
	yaml := `projects:
  - name: backend
    path: services/api
    type: go
  - name: frontend
    path: web
    type: web
`
	os.WriteFile(filepath.Join(dir, ".repo-tokens.yml"), []byte(yaml), 0o644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(cfg.Projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(cfg.Projects))
	}
	if cfg.Projects[0].Name != "backend" {
		t.Errorf("expected first project name 'backend', got %s", cfg.Projects[0].Name)
	}
	if cfg.Projects[1].Path != "web" {
		t.Errorf("expected second project path 'web', got %s", cfg.Projects[1].Path)
	}
}

func TestToProjects_UnknownTypeEmptyInclude(t *testing.T) {
	cfg := &Config{
		Projects: []Project{
			{Name: "custom", Path: "lib", Type: "nonexistent"},
		},
	}

	projects := ToProjects(cfg)
	if len(projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(projects))
	}
	p := projects[0]
	if p.Name != "custom" {
		t.Errorf("expected name 'custom', got %s", p.Name)
	}
	if p.Path != "lib" {
		t.Errorf("expected path 'lib', got %s", p.Path)
	}
	if p.Preset.Name != "nonexistent" {
		t.Errorf("expected preset name 'nonexistent', got %s", p.Preset.Name)
	}
	if p.Preset.Extensions != nil {
		t.Errorf("expected nil extensions for unknown type with empty include, got %v", p.Preset.Extensions)
	}
}

func TestToProjects_UnknownTypeWithInclude(t *testing.T) {
	cfg := &Config{
		Projects: []Project{
			{Name: "custom", Path: "lib", Type: "nonexistent", Include: []string{".xyz"}},
		},
	}

	projects := ToProjects(cfg)
	if len(projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(projects))
	}
	if len(projects[0].Preset.Extensions) != 1 || projects[0].Preset.Extensions[0] != ".xyz" {
		t.Errorf("expected extensions [.xyz], got %v", projects[0].Preset.Extensions)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".repo-tokens.yml"), []byte(":\ninvalid: [yaml\n"), 0o644)

	_, err := Load(dir)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}
