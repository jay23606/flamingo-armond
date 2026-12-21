package domain

import (
	"maps"
	"slices"
	"testing"
	"unicode"

	"github.com/stretchr/testify/require"
)

func TestCEFRLevel_RankAndValid(t *testing.T) {
	t.Parallel()
	require.Equal(t, 0, CEFRUnknown.Rank())
	require.Equal(t, 1, CEFRA1.Rank())
	require.Equal(t, 5, CEFRC1.Rank())
	require.Equal(t, 6, CEFRC2.Rank())
	require.True(t, CEFRC2.Rank() > CEFRC1.Rank())
	require.False(t, CEFRUnknown.IsValid())
	require.True(t, CEFRA1.IsValid())
	require.True(t, CEFRC1.IsValid())
	require.True(t, CEFRC2.IsValid())
}

func TestParseCEFRLevel(t *testing.T) {
	t.Parallel()
	for _, input := range []string{"A0", "C3", "D1", ""} {
		level, ok := ParseCEFRLevel(input)
		require.False(t, ok, "input %q", input)
		require.Equal(t, CEFRUnknown, level, "input %q", input)
	}
}

var normalizeWordCases = map[string]string{
	"Water":                         "water",
	"  WATER!  ":                    "water",
	"(bank)":                        "bank",
	"ice cream":                     "ice cream",
	"Ice  Cream":                    "ice cream",
	"don't":                         "don't",
	"o'clock":                       "o'clock",
	"’clock":                        "clock",
	"o’clock":                       "o'clock",
	"don’t":                         "don't",
	"don‘t":                         "don't",
	"carry’’on":                     "carry''on",
	"...":                           "",
	"":                              "",
	"artificial\tintelligence":      "artificial intelligence",
	"artificial\u00a0intelligence":  "artificial intelligence",
	"artificial\u3000intelligence":  "artificial intelligence",
	" Artificial \n Intelligence! ": "artificial intelligence",
	"\u0130\u0308":                  "\u00ef",
	"( bank )":                      "bank",
	"! water":                       "water",
	"water!\u00a0":                  "water",
	"~water~":                       "water",
	"$water":                        "water",
	"artificial\r\nintelligence":    "artificial intelligence",
	// NFC gives canonically equivalent inputs a shared key while preserving ligatures.
	"I\u0307":  "i",
	"\u0130":   "i",
	"\ufb01ne": "\ufb01ne",
}

// These seeds include known non-idempotence counterexamples of single-NFC normalization.
var normalizeWordIdempotenceInputs = []string{
	"\u0130\u0308", "\u0130\u0301", "\u212b", "\u212a", "\u2126", "a  b", "\t'x'\t",
}

func normalizeWordSeeds() []string {
	return append(slices.Collect(maps.Keys(normalizeWordCases)), normalizeWordIdempotenceInputs...)
}

func TestNormalizeWord(t *testing.T) {
	t.Parallel()
	for in, want := range normalizeWordCases {
		require.Equal(t, want, NormalizeWord(in), "input %q", in)
	}
}

func TestNormalizeWord_CollapsesEveryUnicodeSpaceRune(t *testing.T) {
	t.Parallel()
	for r := rune(0); r <= 0xFFFF; r++ {
		if !unicode.IsSpace(r) {
			continue
		}
		sep := string(r)
		require.Equal(t, "a b", NormalizeWord("a"+sep+sep+"b"), "separator U+%04X", r)
	}
}

func FuzzNormalizeWord_Idempotent(f *testing.F) {
	for _, in := range normalizeWordSeeds() {
		f.Add(in)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n := NormalizeWord(s)
		if NormalizeWord(n) != n {
			t.Fatalf("NormalizeWord not idempotent for %q: %q -> %q", s, n, NormalizeWord(n))
		}
	})
}
