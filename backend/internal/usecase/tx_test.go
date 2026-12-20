package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"backend/internal/repository"
)

func TestRunInTx_NilRunner_InvokesFunction(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("function failed")
	calls := 0
	err := runInTx(context.Background(), nil, func(tx repository.Tx) error {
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

func TestRepositoryTx_ExposesNoMethods(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeFor[repository.Tx]()
	exported := 0
	for i := range typ.NumMethod() {
		if typ.Method(i).IsExported() {
			exported++
		}
	}
	if exported != 0 {
		t.Fatalf("repository.Tx exposes %d methods, want 0", exported)
	}
}
