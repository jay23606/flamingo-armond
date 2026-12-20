package repository

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func TestClampPageSize_Property(t *testing.T) {
	t.Parallel()

	for _, want := range []int{-1, 0, 100, 101, 102} {
		require.Equal(t, max(0, min(want, 101)), ClampPageSize(want), "want=%d", want)
	}
	rapid.Check(t, func(t *rapid.T) {
		want := rapid.IntRange(-10, 300).Draw(t, "want")
		require.Equal(t, max(0, min(want, 101)), ClampPageSize(want), "want=%d", want)
	})
}

func TestSearchLikePattern_Property(t *testing.T) {
	t.Parallel()

	pattern, ok := searchLikePattern(nil)
	require.Empty(t, pattern)
	require.False(t, ok)

	whitespace := rapid.StringOf(rapid.SampledFrom([]rune{' ', '\t', '\n', '\r', '\u2003'}))
	term := rapid.StringOf(rapid.SampledFrom([]rune{'a', 'b', '%', '_', '\\', ' '}))
	rapid.Check(t, func(t *rapid.T) {
		blank := whitespace.Draw(t, "blank")
		pattern, ok := searchLikePattern(&blank)
		require.Empty(t, pattern)
		require.False(t, ok)

		search := whitespace.Draw(t, "prefix") + term.Draw(t, "term") + whitespace.Draw(t, "suffix")
		trimmed := strings.TrimSpace(search)
		pattern, ok = searchLikePattern(&search)
		if trimmed == "" {
			require.Empty(t, pattern)
			require.False(t, ok)
		} else {
			require.Equal(t, "%"+escapeLikePattern(trimmed)+"%", pattern)
			require.True(t, ok)
		}
	})
}
