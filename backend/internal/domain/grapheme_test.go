package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

const kssa = "\u0915\u094D\u0937"

func TestGraphemeCount_Pins(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"empty", "", 0},
		{"ASCII", "abc", 3},
		{"Indic conjunct", kssa, 1},
		{"ZWJ family emoji", "\U0001F468\u200D\U0001F469\u200D\U0001F467\u200D\U0001F466", 1},
		{"combining accent", "e\u0301", 1},
		{"CRLF", "a\r\nb", 3},
		{"invalid UTF-8", "\xff\xfe", 2},
		{"ANSI escape", "\x1b[31m", 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, GraphemeCount(tt.input))
		})
	}
}

func TestGraphemeCount_Property_AdditiveOverASCII(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		s := rapid.StringMatching("[ -~]*").Draw(t, "printable ASCII")
		require.Equal(t, len(s), GraphemeCount(s))
	})
}
