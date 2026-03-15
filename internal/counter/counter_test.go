package counter

import (
	"fmt"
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

func TestCount_ConcurrentCorrectness(t *testing.T) {
	// Create enough files to exercise multiple goroutines (workers = min(8, len(files))).
	const numFiles = 50
	dir := t.TempDir()
	content := []byte("package main\n\nfunc hello() { println(\"hello world\") }\n")

	for i := range numFiles {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("file_%03d.go", i)), content, 0o644)
	}

	preset := detect.Preset{
		Name:       "go",
		Extensions: []string{".go"},
	}
	project := detect.Project{Name: "test", Path: ".", Preset: &preset}

	// Run the count, which uses goroutines + atomics internally.
	// With -race flag this will catch data races.
	result, err := Count(dir, project, "cl100k_base")
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if result.Files != numFiles {
		t.Errorf("expected %d files, got %d", numFiles, result.Files)
	}
	if result.Tokens == 0 {
		t.Error("expected non-zero total tokens")
	}

	// Verify the per-file results sum to the total.
	var sum int
	for _, ft := range result.TopFiles {
		sum += ft.Tokens
	}
	if sum != result.Tokens {
		t.Errorf("TopFiles token sum %d != total %d", sum, result.Tokens)
	}

	// Verify TopFiles is sorted in descending order by token count.
	for i := 0; i < len(result.TopFiles)-1; i++ {
		if result.TopFiles[i].Tokens < result.TopFiles[i+1].Tokens {
			t.Errorf("TopFiles not sorted: [%d].Tokens=%d < [%d].Tokens=%d",
				i, result.TopFiles[i].Tokens, i+1, result.TopFiles[i+1].Tokens)
			break
		}
	}
}

func TestCount_WithoutTests(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main_test.go"), []byte("package main\n"), 0o644)

	// Also create a test directory that should be skipped.
	testDir := filepath.Join(dir, "testdata")
	os.MkdirAll(testDir, 0o755)
	os.WriteFile(filepath.Join(testDir, "fixture.go"), []byte("package testdata\n"), 0o644)

	preset := detect.Preset{
		Name:       "go",
		Extensions: []string{".go"},
	}
	project := detect.WithoutTests(detect.Project{Name: "test", Path: ".", Preset: &preset})

	result, err := Count(dir, project, "cl100k_base")
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file (test file and testdata excluded), got %d", result.Files)
	}
	// Verify the only file counted is main.go.
	if len(result.TopFiles) != 1 {
		t.Fatalf("expected 1 TopFile entry, got %d", len(result.TopFiles))
	}
	if result.TopFiles[0].Path != "main.go" {
		t.Errorf("expected main.go, got %s", result.TopFiles[0].Path)
	}
}
