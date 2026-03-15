package badge

import "testing"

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
