package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"backend/internal/repository"
)

func TestNewTxRunner_NilDB_ReturnsNil(t *testing.T) {
	t.Parallel()

	if got := repository.NewTxRunner(nil); got != nil {
		t.Fatalf("repository.NewTxRunner(nil) = non-nil runner, want nil")
	}
}

func TestNewTxRunner_NonNilDB_ReturnsRunner(t *testing.T) {
	t.Parallel()

	// A zero-value *gorm.DB is enough to assert the returned func is non-nil.
	// The runner is never invoked here, so no live connection is dereferenced.
	if got := repository.NewTxRunner(&gorm.DB{}); got == nil {
		t.Fatalf("repository.NewTxRunner(&gorm.DB{}) = nil runner, want non-nil")
	}
}

func TestNewTxRunner_RollsBackOnError(t *testing.T) {
	wantErr := errors.New("transaction failed")
	checkTxRunner(t, wantErr, 0)
}

func TestNewTxRunner_CommitsOnNil(t *testing.T) {
	checkTxRunner(t, nil, 1)
}

func checkTxRunner(t *testing.T, callbackErr error, wantRows int64) {
	t.Helper()
	ctx := context.Background()
	id := uuid.NewString()
	db := testDB.GORM
	run := repository.NewTxRunner(db)
	err := run(ctx, func(tx repository.Tx) error {
		if err := repository.ConnForTest(tx).Exec("INSERT INTO auth.users (id, email) VALUES (?, ?)", id, id+"@test").Error; err != nil {
			return err
		}
		return callbackErr
	})
	require.ErrorIs(t, err, callbackErr)

	var rows int64
	require.NoError(t, db.WithContext(ctx).Table("auth.users").Where("id = ?", id).Count(&rows).Error)
	require.Equal(t, wantRows, rows)
}

func TestTx_ConnIsTheTransactionHandle(t *testing.T) {
	id := uuid.NewString()
	run := repository.NewTxRunner(testDB.GORM)
	err := run(t.Context(), func(tx repository.Tx) error {
		if err := repository.ConnForTest(tx).Exec("INSERT INTO auth.users (id, email) VALUES (?, ?)", id, id+"@test").Error; err != nil {
			return err
		}

		var ids [2]int64
		for i := range ids {
			if err := repository.ConnForTest(tx).Raw("SELECT txid_current_if_assigned()").Row().Scan(&ids[i]); err != nil {
				return err
			}
		}
		require.Equal(t, ids[0], ids[1])
		return nil
	})
	require.NoError(t, err)
}
