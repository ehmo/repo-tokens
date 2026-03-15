package config

import (
	"os"
	"path/filepath"

	"github.com/ehmo/repo-tokens/internal/detect"
	"gopkg.in/yaml.v3"
)

// Config is the .repo-tokens.yml file format.
type Config struct {
	ContextWindow int       `yaml:"context-window"`
	Encoding      string    `yaml:"encoding"`
	Projects      []Project `yaml:"projects"`
}

// Project defines a project override in the config file.
type Project struct {
	Name    string   `yaml:"name"`
	Path    string   `yaml:"path"`
	Type    string   `yaml:"type"`
	Include []string `yaml:"include"`
	Exclude []string `yaml:"exclude"`
}

// Load reads .repo-tokens.yml from dir. Returns nil if the file doesn't exist.
func Load(dir string) (*Config, error) {
	data, err := os.ReadFile(filepath.Join(dir, ".repo-tokens.yml"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Encoding == "" {
		cfg.Encoding = "cl100k_base"
	}
	return &cfg, nil
}

// ToProjects converts config projects to detect.Projects.
func ToProjects(cfg *Config) []detect.Project {
	projects := make([]detect.Project, 0, len(cfg.Projects))
	for _, cp := range cfg.Projects {
		preset := detect.FindPreset(cp.Type)
		if preset == nil {
			preset = &detect.Preset{
				Name:       cp.Type,
				Extensions: cp.Include,
				SkipDirs:   cp.Exclude,
			}
		} else if len(cp.Include) > 0 || len(cp.Exclude) > 0 {
			merged := *preset
			if len(cp.Include) > 0 {
				merged.Extensions = appendUnique(merged.Extensions, cp.Include)
			}
			if len(cp.Exclude) > 0 {
				merged.SkipDirs = appendNew(merged.SkipDirs, cp.Exclude)
			}
			preset = &merged
		}
		projects = append(projects, detect.Project{Name: cp.Name, Path: cp.Path, Preset: preset})
	}
	return projects
}

// appendUnique returns a new slice containing base plus any items from extra
// not already in base.
func appendUnique(base, extra []string) []string {
	seen := make(map[string]bool, len(base))
	for _, s := range base {
		seen[s] = true
	}
	out := make([]string, len(base), len(base)+len(extra))
	copy(out, base)
	for _, s := range extra {
		if !seen[s] {
			out = append(out, s)
		}
	}
	return out
}

// appendNew returns a new slice with all items from both slices (no dedup).
func appendNew(base, extra []string) []string {
	out := make([]string, 0, len(base)+len(extra))
	out = append(out, base...)
	out = append(out, extra...)
	return out
}
