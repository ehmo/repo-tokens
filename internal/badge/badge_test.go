package badge

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPercentage(t *testing.T) {
	tests := []struct {
		name          string
		tokens        int
		contextWindow int
		want          int
	}{
		{"zero tokens", 0, 200_000, 0},
		{"zero context window", 1000, 0, 0},
		{"both zero", 0, 0, 0},
		{"50 percent", 100_000, 200_000, 50},
		{"small fraction", 1000, 200_000, 1},
		{"over 100 percent", 400_000, 200_000, 200},
		{"exact 100 percent", 200_000, 200_000, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Percentage(tt.tokens, tt.contextWindow)
			if got != tt.want {
				t.Errorf("Percentage(%d, %d) = %d, want %d", tt.tokens, tt.contextWindow, got, tt.want)
			}
		})
	}
}

func TestFormatTokens(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1.0k"},
		{1500, "1.5k"},
		{99_999, "100.0k"},
		{100_000, "100k"},
		{500_000, "500k"},
		{999_499, "999k"},
		{999_500, "1.0M"},
		{999_999, "1.0M"},
		{1_000_000, "1.0M"},
		{1_500_000, "1.5M"},
		{10_000_000, "10.0M"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatTokens(tt.n)
			if got != tt.want {
				t.Errorf("FormatTokens(%d) = %q, want %q", tt.n, got, tt.want)
			}
		})
	}
}

func TestRenderSVG_WidthUsesRuneCount(t *testing.T) {
	// The middle dot (U+00B7) is 2 bytes in UTF-8 but 1 visual character.
	// Width should be based on rune count, not byte count.
	tests := []struct {
		name      string
		value     string
		wantRunes int
	}{
		{"ascii only", "10k-25%", 7},
		{"with middle dot", "10k · 25%", 9}, // · is U+00B7, 2 bytes
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := utf8.RuneCountInString(tt.value); got != tt.wantRunes {
				t.Fatalf("precondition: expected %d runes, got %d", tt.wantRunes, got)
			}

			svg := renderSVG("tokens", tt.value, "desc", "#4c1", "https://example.com")

			// Expected value section width: rune_count * 7 + 10
			const cw = 7
			labelWidth := len("tokens")*cw + 10
			valueWidth := tt.wantRunes*cw + 10
			totalWidth := labelWidth + valueWidth

			widthAttr := fmt.Sprintf(`width="%d"`, totalWidth)
			if !strings.Contains(svg, widthAttr) {
				t.Errorf("expected SVG to contain %s (rune-based width)\nsvg: %s", widthAttr, svg)
			}

			// Also verify it would be wrong with byte count if multi-byte chars present
			if len(tt.value) != tt.wantRunes {
				byteWidth := labelWidth + len(tt.value)*cw + 10
				wrongAttr := fmt.Sprintf(`width="%d"`, byteWidth)
				if strings.Contains(svg, wrongAttr) {
					t.Errorf("SVG width appears to use byte count (%d) instead of rune count (%d)",
						len(tt.value), tt.wantRunes)
				}
			}
		})
	}
}

func TestSVG(t *testing.T) {
	tests := []struct {
		name          string
		tokens        int
		contextWindow int
		repoURL       string
		wantContains  []string
	}{
		{
			name:          "basic badge",
			tokens:        50_000,
			contextWindow: 200_000,
			repoURL:       "https://github.com/test/repo",
			wantContains: []string{
				`<svg xmlns="http://www.w3.org/2000/svg"`,
				`</svg>`,
				`>tokens</text>`,
				`50.0k`,
				`25%`,
				`#4c1`,
				`xlink:href="https://github.com/test/repo"`,
			},
		},
		{
			name:          "high percentage uses warning color",
			tokens:        150_000,
			contextWindow: 200_000,
			repoURL:       "",
			wantContains: []string{
				`#e05d44`,
				`xlink:href="` + DefaultLinkURL + `"`,
				`150k`,
				`75%`,
			},
		},
		{
			name:          "medium percentage uses yellow",
			tokens:        60_000,
			contextWindow: 200_000,
			repoURL:       "https://example.com",
			wantContains: []string{
				`#97ca00`,
				`60.0k`,
				`30%`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SVG(tt.tokens, tt.contextWindow, tt.repoURL)
			for _, want := range tt.wantContains {
				if !strings.Contains(got, want) {
					t.Errorf("SVG output missing %q\ngot: %s", want, got)
				}
			}
		})
	}
}
