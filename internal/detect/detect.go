package detect

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ByMarkers walks the directory tree looking for project markers.
// Stops recursing into directories that are already detected as projects.
func ByMarkers(root string) []Project {
	if preset := matchPreset(root); preset != nil {
		return []Project{{
			Name:   filepath.Base(root),
			Path:   ".",
			Preset: preset,
		}}
	}

	var projects []Project
	detected := make(map[string]bool)

	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: walk: %v\n", err)
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if rel == "." {
			return nil
		}
		if depth := strings.Count(rel, string(filepath.Separator)) + 1; depth > 4 {
			return filepath.SkipDir
		}

		name := d.Name()
		if skipDir(name) {
			return filepath.SkipDir
		}
		for dp := range detected {
			if strings.HasPrefix(rel, dp+string(filepath.Separator)) {
				return filepath.SkipDir
			}
		}

		if preset := matchPreset(path); preset != nil {
			projects = append(projects, Project{Name: name, Path: rel, Preset: preset})
			detected[rel] = true
			return filepath.SkipDir
		}
		return nil
	})
	return projects
}

// ByExtensions scans all files and groups by language based on extension.
// Used as fallback when no project markers are found.
func ByExtensions(root string) []Project {
	extToLang := buildExtToLang()
	counts := make(map[string]int)

	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: walk: %v\n", err)
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if skipDir(name) {
				return filepath.SkipDir
			}
			return nil
		}
		if GlobalSkipFiles[d.Name()] {
			return nil
		}
		if lang, ok := extToLang[strings.ToLower(filepath.Ext(path))]; ok {
			counts[lang]++
		}
		return nil
	})

	if len(counts) == 0 {
		return nil
	}

	type lc struct {
		lang  string
		count int
	}
	sorted := make([]lc, 0, len(counts))
	for lang, n := range counts {
		sorted = append(sorted, lc{lang, n})
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].count > sorted[j].count })

	projects := make([]Project, 0, len(sorted))
	for _, s := range sorted {
		if p := FindPreset(s.lang); p != nil {
			projects = append(projects, Project{Name: s.lang, Path: ".", Preset: p})
		}
	}
	return projects
}

// Auto detects projects using markers first, supplemented by extension-based
// detection for languages not already covered. Falls back to a generic preset
// if nothing is detected.
func Auto(root string) []Project {
	projects := ByMarkers(root)

	// Supplement with extension-detected languages not already covered.
	covered := make(map[string]bool, len(projects))
	for _, p := range projects {
		covered[p.Preset.Name] = true
	}
	for _, ext := range ByExtensions(root) {
		if !covered[ext.Preset.Name] {
			projects = append(projects, ext)
		}
	}

	if len(projects) == 0 {
		gp := GenericPreset()
		projects = []Project{{
			Name:   filepath.Base(root),
			Path:   ".",
			Preset: &gp,
		}}
	}
	return projects
}

// skipDir reports whether a directory name should be skipped during walks.
func skipDir(name string) bool {
	return GlobalSkipDirs[name] || strings.HasPrefix(name, ".")
}

func matchPreset(dir string) *Preset {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make(map[string]bool, len(entries))
	for _, e := range entries {
		names[e.Name()] = true
	}

	for i := range Presets {
		p := &Presets[i]
		for _, marker := range p.Markers {
			if strings.Contains(marker, "*") {
				for name := range names {
					if matched, _ := filepath.Match(marker, name); matched {
						return p
					}
				}
			} else if names[marker] {
				return p
			}
		}
	}
	return nil
}
