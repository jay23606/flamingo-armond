package usecase

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRunConcurrently_RunsAtTheSameTime(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var started atomic.Int32
	ready := make(chan struct{})
	read := func(ctx context.Context) error {
		if started.Add(1) == 3 {
			close(ready)
		}
		select {
		case <-ready:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	require.NoError(t, runConcurrently(ctx, read, read, read))
	require.Equal(t, int32(3), started.Load())
}

func TestRunConcurrently_FirstErrorCancelsTheRest(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	started := make(chan struct{}, 2)
	stopped := make(chan error, 2)
	first := errors.New("read failed")
	fail := func(ctx context.Context) error {
		for range 2 {
			select {
			case <-started:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return first
	}
	wait := func(ctx context.Context) error {
		started <- struct{}{}
		<-ctx.Done()
		stopped <- ctx.Err()
		return ctx.Err()
	}
	require.ErrorIs(t, runConcurrently(ctx, fail, wait, wait), first)
	require.Len(t, stopped, 2)
	require.ErrorIs(t, <-stopped, context.Canceled)
	require.ErrorIs(t, <-stopped, context.Canceled)
}

func TestRunConcurrently_PanicBecomesError(t *testing.T) {
	t.Parallel()
	err := runConcurrently(t.Context(), func(context.Context) error {
		panic("read panicked")
	})
	require.ErrorContains(t, err, "read panicked")
}
