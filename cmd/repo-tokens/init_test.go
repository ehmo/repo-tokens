package main

import (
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
