package main

import (
	"os"
	"testing"
)

func TestEnv_EmptyVsUnset(t *testing.T) {
	tests := []struct {
		name    string
		setVar  bool
		value   string
		def     string
		want    string
	}{
		{"unset returns default", false, "", "fallback", "fallback"},
		{"empty string returns empty", true, "", "fallback", ""},
		{"non-empty returns value", true, "custom", "fallback", "custom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "TEST_ENV_" + t.Name()
			os.Unsetenv(key)
			if tt.setVar {
				t.Setenv(key, tt.value)
			}
			got := env(key, tt.def)
			if got != tt.want {
				t.Errorf("env(%q, %q) = %q, want %q", key, tt.def, got, tt.want)
			}
		})
	}
}
