package usecase

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestRunInTx_NilRunner_InvokesFunction(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("function failed")
	calls := 0
	err := runInTx(context.Background(), nil, func(tx *gorm.DB) error {
		calls++
		if tx != nil {
			t.Fatalf("tx = %p, want nil", tx)
		}
		return wantErr
	})

	if err != wantErr {
		t.Fatalf("runInTx() error = %v, want %v", err, wantErr)
	}
	if calls != 1 {
		t.Fatalf("function calls = %d, want 1", calls)
	}
}
