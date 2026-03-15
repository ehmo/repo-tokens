# Changelog v1.2.0

## Bug fixes

### Detection & counting
- Extension-only languages (Shell, SQL, YAML, Markdown, etc.) were excluded from repos that had marker-detected projects. A Go repo with `.sh` scripts just wouldn't count the shell files. Fixed.
- Kotlin and Java files are unified under a single JVM project when detected via Gradle/Maven markers, instead of showing as two confusing separate entries.
- Mixed-case file extensions like `.Rmd` were invisible to extension-based detection because one code path lowercased the lookup key and another didn't.
- Glob-based markers like `*.xcodeproj` work in extension-based detection.

### Configuration
- CLI flags (`--context-window`, `--encoding`) take precedence over `.repo-tokens.yml` config values. Before this, the config would override whatever you passed on the command line with no warning.
- The `include` field in project configs merges with the preset's extensions instead of being ignored for known project types like `go` or `web`.
- Removed a dead `exclude` field from the top-level config that was parsed from YAML but never did anything.

### GitHub Actions
- Action inputs (`context-window`, `encoding`) are no longer overridden by config file values.
- Setting an action input to empty string disables that feature (badge generation, README updates) instead of falling back to defaults.
- Invalid integer values in `context-window` input produce a warning instead of using the default with no indication.

### Badge & output
- Fixed division-by-zero when `--context-window 0` is passed (previously produced garbage badge output).
- `FormatTokens` no longer displays "1000.0k" near the million boundary. Switches to "1.0M" at 999,500.
- Negative token counts (from upstream bugs) display as "0" instead of "-1.5k".
- Badge SVG width calculation uses character count instead of byte count, fixing a 7px width error caused by the UTF-8 middle dot.
- Regex replacement in README marker updates no longer corrupts output when badge text or URLs contain `$` characters.
- HTML special characters in URLs and badge text are escaped in README output.

### File handling
- `repo-tokens init` works in git worktrees. It used to always generate a workflow targeting "main" because it couldn't follow the `.git` file's `gitdir:` pointer.
- Branch detection checks `.git/packed-refs` as a fallback, which matters for repos where refs are packed (common after `git gc` or fresh clones).
- README file permissions are preserved when updating markers. Before, every update would reset permissions to 0644.
- Directory walk errors (permission denied, broken symlinks) are logged to stderr instead of swallowed. Applies to both file counting and project detection.
- YAML values in generated config files are quoted to handle special characters in project names and paths.
- Branch names in generated workflow YAML are quoted.

### Test exclusion
- The directory name "uitests" is excluded when skipping test directories (was falling through both the suffix check and the exact-name check).

## Internal

### Tests
Added test suites across all 6 packages. There were zero tests before this release.
- Badge: percentage calculation, token formatting boundaries, SVG output structure and colors
- Config: loading, merging, roundtrip validity, edge cases
- Counter: basic counting, binary file skipping, concurrent correctness with race detection, test file exclusion, TopFiles sort order
- Detect: marker matching, glob patterns, mixed-case extensions, Auto() supplement behavior, monorepo layouts, overlap prevention
- Readme: marker updates, HTML escaping, insertion
- Scan: config override precedence
- Action: env var handling (empty vs unset)
- Init: configYAML roundtrip, worktree branch detection

### Refactoring
- Extracted `detect.Auto()` as the single entry point for project detection, replacing duplicated logic in scan and init.
- Precomputed preset lookup maps and extension-to-language mappings at init time instead of rebuilding per call.
- Unexported internal-only symbols (`ByMarkers`, `ByExtensions`, `GenericPreset`, `Color`, `BuildExtToLang`) to reduce the public API surface.
- Consolidated duplicate URL fallback logic into `badge.LinkURL()`.
- Replaced hand-rolled helpers with stdlib equivalents (`slices.Concat`, `slices.SortFunc`).
- Removed dead code: unused `IsMarkerPreset()` function, unreachable Scala `"project/target"` skip entry, dead uppercase extension entries.
- Converted suffix check chains to table-driven loops.
