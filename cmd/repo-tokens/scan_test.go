package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScan_ContextWindowSetPreventsConfigOverride(t *testing.T) {
	dir := t.TempDir()
	// Config specifies different context-window and encoding than defaults.
	// Both use cl100k_base variants to avoid network fetches for other encodings.
	cfgYAML := `context-window: 128000
encoding: cl100k_base
`
	os.WriteFile(filepath.Join(dir, ".repo-tokens.yml"), []byte(cfgYAML), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test\n"), 0o644)

	tests := []struct {
		name             string
		contextWindow    int
		contextWindowSet bool
		wantCtxWin       int
	}{
		{
			name:             "flag not set, config overrides",
			contextWindow:    200_000,
			contextWindowSet: false,
			wantCtxWin:       128_000,
		},
		{
			name:             "flag set, config does not override",
			contextWindow:    200_000,
			contextWindowSet: true,
			wantCtxWin:       200_000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := scan(ScanParams{
				Target:           dir,
				ContextWindow:    tt.contextWindow,
				Encoding:         "cl100k_base",
				ContextWindowSet: tt.contextWindowSet,
				EncodingSet:      true,
			})
			if result.ContextWindow != tt.wantCtxWin {
				t.Errorf("ContextWindow = %d, want %d", result.ContextWindow, tt.wantCtxWin)
			}
		})
	}
}
