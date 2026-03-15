package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestByMarkers_GoProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)

	projects := ByMarkers(dir)
	if len(projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(projects))
	}
	if projects[0].Preset.Name != "go" {
		t.Errorf("expected go preset, got %s", projects[0].Preset.Name)
	}
	if projects[0].Path != "." {
		t.Errorf("expected path '.', got %s", projects[0].Path)
	}
}

func TestByMarkers_NoMarkers(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "foo.txt"), []byte("hello\n"), 0o644)

	projects := ByMarkers(dir)
	if len(projects) != 0 {
		t.Fatalf("expected 0 projects, got %d", len(projects))
	}
}

func TestByMarkers_Monorepo(t *testing.T) {
	dir := t.TempDir()
	sub1 := filepath.Join(dir, "svc-a")
	sub2 := filepath.Join(dir, "svc-b")
	os.MkdirAll(sub1, 0o755)
	os.MkdirAll(sub2, 0o755)
	os.WriteFile(filepath.Join(sub1, "go.mod"), []byte("module a\n"), 0o644)
	os.WriteFile(filepath.Join(sub2, "Cargo.toml"), []byte("[package]\n"), 0o644)

	projects := ByMarkers(dir)
	if len(projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(projects))
	}

	names := map[string]bool{}
	for _, p := range projects {
		names[p.Preset.Name] = true
	}
	if !names["go"] || !names["rust"] {
		t.Errorf("expected go and rust presets, got %v", names)
	}
}

func TestMatchPreset_GlobMarkers(t *testing.T) {
	tests := []struct {
		name       string
		marker     string // file to create in the temp dir
		wantPreset string
	}{
		{"nimble", "mylib.nimble", "nim"},
		{"xcodeproj", "MyApp.xcodeproj", "swift"},
		{"csproj", "MyApp.csproj", "csharp"},
		{"fsproj", "MyApp.fsproj", "fsharp"},
		{"cabal", "mylib.cabal", "haskell"},
		{"tf", "main.tf", "terraform"},
		{"rockspec", "mylib-1.0.rockspec", "lua"},
		{"sln", "MyApp.sln", "csharp"},
		{"opam", "mylib.opam", "ocaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			os.WriteFile(filepath.Join(dir, tt.marker), []byte(""), 0o644)

			projects := ByMarkers(dir)
			if len(projects) != 1 {
				t.Fatalf("expected 1 project, got %d", len(projects))
			}
			if projects[0].Preset.Name != tt.wantPreset {
				t.Errorf("expected %s preset, got %s", tt.wantPreset, projects[0].Preset.Name)
			}
		})
	}
}

func TestByExtensions_GoFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "util.go"), []byte("package main\n"), 0o644)

	projects := ByExtensions(dir)
	if len(projects) == 0 {
		t.Fatal("expected at least 1 project")
	}
	if projects[0].Preset.Name != "go" {
		t.Errorf("expected go preset first, got %s", projects[0].Preset.Name)
	}
}

func TestByExtensions_MultipleLanguages(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "script.sh"), []byte("#!/bin/bash\n"), 0o644)

	projects := ByExtensions(dir)
	names := map[string]bool{}
	for _, p := range projects {
		names[p.Preset.Name] = true
	}
	if !names["go"] || !names["shell"] {
		t.Errorf("expected go and shell, got %v", names)
	}
}

func TestByExtensions_SkipsDotDirs(t *testing.T) {
	dir := t.TempDir()
	hidden := filepath.Join(dir, ".hidden")
	os.MkdirAll(hidden, 0o755)
	os.WriteFile(filepath.Join(hidden, "secret.go"), []byte("package x\n"), 0o644)

	projects := ByExtensions(dir)
	if len(projects) != 0 {
		t.Errorf("expected 0 projects from hidden dirs, got %d", len(projects))
	}
}
