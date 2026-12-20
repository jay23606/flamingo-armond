package usecase

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func TestBuildConnection_Property_PageInvariants(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		first := rapid.IntRange(1, 100).Draw(t, "first")
		count := rapid.IntRange(0, 150).Draw(t, "count")
		after := rapid.Bool().Draw(t, "hasAfter")
		rows := make([]string, count)
		for i := range rows {
			rows[i] = strconv.Itoa(i + 1)
		}
		total := int64(count + 17)
		spec := connectionSpec[string]{
			ordering: PageOrdering{OrderBy: "position", Direction: "ASC"},
			id:       func(id string) string { return id },
			orderKey: func(id string) (string, string, bool) { return id, "key-" + id, true },
		}
		got, err := buildConnection(first, after, spec, func(want int) ([]string, error) {
			require.Equal(t, first+1, want)
			return rows[:min(want, count)], nil
		}, func(context.Context) (int64, error) { return total, nil })
		require.NoError(t, err)
		expected := rows[:min(count, first)]
		require.Equal(t, expected, got.Items)
		require.Equal(t, count > first, got.HasNext)
		require.Equal(t, after, got.HasPrev)
		require.Equal(t, total, mustCountTotal(t, got.CountTotal))
		require.Equal(t, spec.ordering, got.Ordering)
		var start, end string
		if len(expected) > 0 {
			start, end = expected[0], expected[len(expected)-1]
		}
		require.Equal(t, start, got.StartCur)
		require.Equal(t, end, got.EndCur)
		keys := make(map[string]string, len(expected))
		for _, id := range expected {
			keys[id] = "key-" + id
		}
		require.Equal(t, keys, got.OrderKeys)
	})
}

func TestBuildConnection_ZeroFirst_ReturnsTotalOnly(t *testing.T) {
	t.Parallel()
	got, err := buildConnection(0, true, connectionSpec[string]{}, func(want int) ([]string, error) {
		require.Zero(t, want)
		return nil, nil
	}, func(context.Context) (int64, error) { return 42, nil })
	require.NoError(t, err)
	require.Empty(t, got.Items)
	require.False(t, got.HasNext)
	require.False(t, got.HasPrev)
	require.Equal(t, int64(42), mustCountTotal(t, got.CountTotal))
	require.Equal(t, map[string]string{}, got.OrderKeys)
}

func TestBuildConnection_FetchErrorIsUnwrapped(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("fetch failed")
	got, err := buildConnection(1, false, connectionSpec[string]{}, func(int) ([]string, error) {
		return nil, sentinel
	}, func(context.Context) (int64, error) { return 0, nil })
	require.Nil(t, got)
	require.Same(t, sentinel, err)
}

func mustCountTotal(t require.TestingT, count func(context.Context) (int64, error)) int64 {
	total, err := count(context.Background())
	require.NoError(t, err)
	return total
}

func TestBuildConnection_CountIsLazy(t *testing.T) {
	t.Parallel()
	calls := 0
	got, err := buildConnection(1, false, connectionSpec[string]{}, func(int) ([]string, error) {
		return nil, nil
	}, func(context.Context) (int64, error) {
		calls++
		return 7, nil
	})
	require.NoError(t, err)
	require.Zero(t, calls)
	require.Equal(t, int64(7), mustCountTotal(t, got.CountTotal))
	require.Equal(t, 1, calls)
}
