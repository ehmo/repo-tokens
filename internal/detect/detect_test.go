package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func Test_byMarkers_GoProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)

	projects := byMarkers(dir)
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

func Test_byMarkers_NoMarkers(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "foo.txt"), []byte("hello\n"), 0o644)

	projects := byMarkers(dir)
	if len(projects) != 0 {
		t.Fatalf("expected 0 projects, got %d", len(projects))
	}
}

func Test_byMarkers_Monorepo(t *testing.T) {
	dir := t.TempDir()
	sub1 := filepath.Join(dir, "svc-a")
	sub2 := filepath.Join(dir, "svc-b")
	os.MkdirAll(sub1, 0o755)
	os.MkdirAll(sub2, 0o755)
	os.WriteFile(filepath.Join(sub1, "go.mod"), []byte("module a\n"), 0o644)
	os.WriteFile(filepath.Join(sub2, "Cargo.toml"), []byte("[package]\n"), 0o644)

	projects := byMarkers(dir)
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

			projects := byMarkers(dir)
			if len(projects) != 1 {
				t.Fatalf("expected 1 project, got %d", len(projects))
			}
			if projects[0].Preset.Name != tt.wantPreset {
				t.Errorf("expected %s preset, got %s", tt.wantPreset, projects[0].Preset.Name)
			}
		})
	}
}

func Test_byExtensions_GoFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "util.go"), []byte("package main\n"), 0o644)

	projects := byExtensions(dir)
	if len(projects) == 0 {
		t.Fatal("expected at least 1 project")
	}
	if projects[0].Preset.Name != "go" {
		t.Errorf("expected go preset first, got %s", projects[0].Preset.Name)
	}
}

func Test_byExtensions_MultipleLanguages(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "script.sh"), []byte("#!/bin/bash\n"), 0o644)

	projects := byExtensions(dir)
	names := map[string]bool{}
	for _, p := range projects {
		names[p.Preset.Name] = true
	}
	if !names["go"] || !names["shell"] {
		t.Errorf("expected go and shell, got %v", names)
	}
}

func TestAuto_SupplementsMarkersWithExtensions(t *testing.T) {
	dir := t.TempDir()
	// Create a Go project (detected by marker)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	// Also add shell scripts (detected by extension only)
	os.WriteFile(filepath.Join(dir, "build.sh"), []byte("#!/bin/bash\n"), 0o644)

	projects := Auto(dir)
	names := map[string]bool{}
	for _, p := range projects {
		names[p.Preset.Name] = true
	}
	if !names["go"] {
		t.Error("expected go project from markers")
	}
	if !names["shell"] {
		t.Error("expected shell project supplemented by extensions")
	}
}

func TestAuto_NoOverlappingExtensions(t *testing.T) {
	dir := t.TempDir()
	// Create a Java project with Kotlin files (build.gradle.kts marker -> java)
	os.WriteFile(filepath.Join(dir, "build.gradle.kts"), []byte(""), 0o644)
	os.WriteFile(filepath.Join(dir, "Main.java"), []byte("class Main{}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "App.kt"), []byte("fun main(){}\n"), 0o644)

	projects := Auto(dir)

	// Collect all extensions across returned projects
	allExts := map[string][]string{} // ext -> list of project names
	for _, p := range projects {
		for _, ext := range p.Preset.Extensions {
			allExts[ext] = append(allExts[ext], p.Preset.Name)
		}
	}

	for ext, langs := range allExts {
		if len(langs) > 1 {
			t.Errorf("extension %s claimed by multiple projects: %v", ext, langs)
		}
	}
}

func TestAuto_GenericFallback(t *testing.T) {
	dir := t.TempDir()
	// No source files at all, just a text file
	os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hello\n"), 0o644)

	projects := Auto(dir)
	if len(projects) != 1 {
		t.Fatalf("expected 1 generic project, got %d", len(projects))
	}
	if projects[0].Preset.Name != "generic" {
		t.Errorf("expected generic preset, got %s", projects[0].Preset.Name)
	}
}

func TestAuto_MonorepoWithExtensionFiles(t *testing.T) {
	dir := t.TempDir()

	// Marker-detected Go project in a subdirectory.
	backend := filepath.Join(dir, "apps", "backend")
	os.MkdirAll(backend, 0o755)
	os.WriteFile(filepath.Join(backend, "go.mod"), []byte("module backend\n"), 0o644)
	os.WriteFile(filepath.Join(backend, "main.go"), []byte("package main\n"), 0o644)

	// Extension-only shell scripts at root level.
	scripts := filepath.Join(dir, "scripts")
	os.MkdirAll(scripts, 0o755)
	os.WriteFile(filepath.Join(scripts, "deploy.sh"), []byte("#!/bin/bash\n"), 0o644)

	projects := Auto(dir)

	names := map[string]bool{}
	paths := map[string]string{} // name -> path
	for _, p := range projects {
		names[p.Preset.Name] = true
		paths[p.Preset.Name] = p.Path
	}

	if !names["go"] {
		t.Error("expected go project from markers")
	}
	if !names["shell"] {
		t.Error("expected shell project from extension detection")
	}
	if paths["go"] != filepath.Join("apps", "backend") {
		t.Errorf("expected go project at apps/backend, got %s", paths["go"])
	}
	if paths["shell"] != "." {
		t.Errorf("expected shell project at '.', got %s", paths["shell"])
	}
}

func Test_byExtensions_SkipsDotDirs(t *testing.T) {
	dir := t.TempDir()
	hidden := filepath.Join(dir, ".hidden")
	os.MkdirAll(hidden, 0o755)
	os.WriteFile(filepath.Join(hidden, "secret.go"), []byte("package x\n"), 0o644)

	projects := byExtensions(dir)
	if len(projects) != 0 {
		t.Errorf("expected 0 projects from hidden dirs, got %d", len(projects))
	}
}

func Test_byExtensions_MixedCaseExtensions(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		wantLang string
	}{
		{
			name:     "Rmd uppercase detected as r",
			files:    map[string]string{"analysis.Rmd": "---\ntitle: test\n---\n"},
			wantLang: "r",
		},
		{
			name:     "rmd lowercase detected as r",
			files:    map[string]string{"analysis.rmd": "---\ntitle: test\n---\n"},
			wantLang: "r",
		},
		{
			name:     "R uppercase detected as r",
			files:    map[string]string{"script.R": "x <- 1\n"},
			wantLang: "r",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, content := range tt.files {
				os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
			}

			projects := byExtensions(dir)
			found := false
			for _, p := range projects {
				if p.Preset.Name == tt.wantLang {
					found = true
					break
				}
			}
			if !found {
				names := make([]string, len(projects))
				for i, p := range projects {
					names[i] = p.Preset.Name
				}
				t.Errorf("expected language %q, got %v", tt.wantLang, names)
			}
		})
	}
}
