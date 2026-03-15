package readme

import (
	"fmt"
	"html"
	"io/fs"
	"os"
	"regexp"
	"strings"
)

// readFileWithMode returns the file contents and its permission mode.
func readFileWithMode(path string) (string, fs.FileMode, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return "", 0, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, err
	}
	return string(data), fi.Mode(), nil
}

// UpdateMarkers replaces content between <!-- marker --> and <!-- /marker -->.
// Returns true if the file was modified.
func UpdateMarkers(path, marker, text, linkURL string) (bool, error) {
	content, mode, err := readFileWithMode(path)
	if err != nil {
		return false, err
	}

	esc := regexp.QuoteMeta(marker)
	re, err := regexp.Compile(fmt.Sprintf(`(?s)(<!--\s*%s\s*-->).*?(<!--\s*/%s\s*-->)`, esc, esc))
	if err != nil {
		return false, err
	}

	linked := fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(linkURL), html.EscapeString(text))
	updated := re.ReplaceAllStringFunc(content, func(match string) string {
		groups := re.FindStringSubmatch(match)
		return groups[1] + linked + groups[2]
	})
	if updated == content {
		return false, nil
	}
	return true, os.WriteFile(path, []byte(updated), mode)
}

// InsertMarkers adds token-count markers to a README if they don't exist.
// Inserts after the first heading line.
func InsertMarkers(path, marker string) (bool, error) {
	content, mode, err := readFileWithMode(path)
	if err != nil {
		return false, err
	}

	esc := regexp.QuoteMeta(marker)
	markerRe := regexp.MustCompile(fmt.Sprintf(`<!--\s*%s\s*-->`, esc))
	if markerRe.MatchString(content) {
		return false, nil
	}

	tag := fmt.Sprintf("\n<!-- %s --><!-- /%s -->\n", marker, marker)
	lines := strings.Split(content, "\n")

	insertAt := -1
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			insertAt = i + 1
			break
		}
	}

	if insertAt == -1 {
		content = tag + "\n" + content
	} else {
		content = strings.Join(lines[:insertAt], "\n") + "\n" + tag + strings.Join(lines[insertAt:], "\n")
	}
	return true, os.WriteFile(path, []byte(content), mode)
}
