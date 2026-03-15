package counter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ehmo/repo-tokens/internal/detect"
)

func TestCount_BasicGoProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)

	preset := detect.Preset{
		Name:       "go",
		Extensions: []string{".go"},
	}
	project := detect.Project{Name: "test", Path: ".", Preset: &preset}

	result, err := Count(dir, project, "cl100k_base")
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file, got %d", result.Files)
	}
	if result.Tokens == 0 {
		t.Error("expected non-zero token count")
	}
}

func TestCount_SkipsBinaryFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "binary.go"), append([]byte("package main\n"), 0), 0o644)

	preset := detect.Preset{
		Name:       "go",
		Extensions: []string{".go"},
	}
	project := detect.Project{Name: "test", Path: ".", Preset: &preset}

	result, err := Count(dir, project, "cl100k_base")
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file (binary skipped), got %d", result.Files)
	}
	if result.SkippedBin != 1 {
		t.Errorf("expected 1 skipped binary, got %d", result.SkippedBin)
	}
}

func TestCount_EmptyProject(t *testing.T) {
	dir := t.TempDir()

	preset := detect.Preset{
		Name:       "go",
		Extensions: []string{".go"},
	}
	project := detect.Project{Name: "test", Path: ".", Preset: &preset}

	result, err := Count(dir, project, "cl100k_base")
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if result.Files != 0 {
		t.Errorf("expected 0 files, got %d", result.Files)
	}
	if result.Tokens != 0 {
		t.Errorf("expected 0 tokens, got %d", result.Tokens)
	}
}

func TestCount_SkipsNonMatchingExtensions(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "readme.md"), []byte("# Hello\n"), 0o644)

	preset := detect.Preset{
		Name:       "go",
		Extensions: []string{".go"},
	}
	project := detect.Project{Name: "test", Path: ".", Preset: &preset}

	result, err := Count(dir, project, "cl100k_base")
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file, got %d", result.Files)
	}
}

func TestCount_SkipDirs(t *testing.T) {
	dir := t.TempDir()
	vendor := filepath.Join(dir, "vendor")
	os.MkdirAll(vendor, 0o755)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(vendor, "lib.go"), []byte("package lib\n"), 0o644)

	preset := detect.Preset{
		Name:       "go",
		Extensions: []string{".go"},
		SkipDirs:   []string{"vendor"},
	}
	project := detect.Project{Name: "test", Path: ".", Preset: &preset}

	result, err := Count(dir, project, "cl100k_base")
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file (vendor skipped), got %d", result.Files)
	}
}
