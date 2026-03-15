package readme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateMarkers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")

	content := "# My Project\n<!-- token-count -->old<!-- /token-count -->\nMore text\n"
	os.WriteFile(path, []byte(content), 0o644)

	ok, err := UpdateMarkers(path, "token-count", "1.0k tokens", "https://example.com")
	if err != nil {
		t.Fatalf("UpdateMarkers returned error: %v", err)
	}
	if !ok {
		t.Fatal("expected file to be modified")
	}

	data, _ := os.ReadFile(path)
	got := string(data)
	if !strings.Contains(got, `<a href="https://example.com">1.0k tokens</a>`) {
		t.Errorf("unexpected content: %s", got)
	}
	if !strings.Contains(got, "<!-- token-count -->") {
		t.Error("missing opening marker")
	}
	if !strings.Contains(got, "<!-- /token-count -->") {
		t.Error("missing closing marker")
	}
}

func TestUpdateMarkers_NoChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")

	content := "# No markers here\n"
	os.WriteFile(path, []byte(content), 0o644)

	ok, err := UpdateMarkers(path, "token-count", "1.0k tokens", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("expected no modification when markers are absent")
	}
}

func TestUpdateMarkers_EscapesHTML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")

	content := "<!-- m -->old<!-- /m -->\n"
	os.WriteFile(path, []byte(content), 0o644)

	ok, err := UpdateMarkers(path, "m", "a<b", `http://x.com/a"b`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatal("expected modification")
	}

	data, _ := os.ReadFile(path)
	got := string(data)
	if strings.Contains(got, `href="http://x.com/a"b"`) {
		t.Error("linkURL not escaped, raw quote in href")
	}
	if !strings.Contains(got, `href="http://x.com/a&#34;b"`) {
		t.Errorf("expected escaped linkURL, got: %s", got)
	}
	if !strings.Contains(got, `>a&lt;b</a>`) {
		t.Errorf("expected escaped text, got: %s", got)
	}
}

func TestInsertMarkers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")

	content := "# My Project\nSome content\n"
	os.WriteFile(path, []byte(content), 0o644)

	ok, err := InsertMarkers(path, "token-count")
	if err != nil {
		t.Fatalf("InsertMarkers returned error: %v", err)
	}
	if !ok {
		t.Fatal("expected file to be modified")
	}

	data, _ := os.ReadFile(path)
	got := string(data)
	if !strings.Contains(got, "<!-- token-count -->") {
		t.Error("missing opening marker")
	}
	if !strings.Contains(got, "<!-- /token-count -->") {
		t.Error("missing closing marker")
	}
}

func TestInsertMarkers_AlreadyExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")

	content := "# My Project\n<!-- token-count --><!-- /token-count -->\n"
	os.WriteFile(path, []byte(content), 0o644)

	ok, err := InsertMarkers(path, "token-count")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("expected no modification when markers already exist")
	}
}
