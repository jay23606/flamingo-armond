package database_test

import (
	"context"
	"database/sql"
	"testing"

	"backend/internal/database"
)

// Parallel execution would race other tests because migrations change global suite state.
func TestNewCardRatioCheckDownUpRoundtrip(t *testing.T) {
	const (
		beforeTightenCheck uint = 20260727000000
		afterTightenCheck  uint = 20260802000000
	)

	ctx := context.Background()
	db := openMigratedDB(t)
	defer db.Close()
	t.Cleanup(func() {
		if err := database.Migrate(testDSN); err != nil {
			t.Errorf("restore latest migration: %v", err)
		}
	})

	sqlDB := sqlDBForTest(t, db)

	requireRatioAccepted(t, ctx, sqlDB, 4, 5)
	requireRatioAccepted(t, ctx, sqlDB, 3, 10)
	requireRatioRejected(t, ctx, sqlDB, 1, 3)
	requireRatioRejected(t, ctx, sqlDB, 1, 21)
	requireRatioRejected(t, ctx, sqlDB, 19, 20)
	requireRatioRejected(t, ctx, sqlDB, 20, 21)
	// SQL does not guarantee AND short-circuiting, so asserting one SQLSTATE would depend on planner evaluation order.
	requireRatioRejected(t, ctx, sqlDB, 1, 0)

	m, err := database.NewMigrateInstanceForTest(testDSN)
	if err != nil {
		t.Fatalf("NewMigrateInstanceForTest: %v", err)
	}
	defer func() {
		if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
			t.Logf("migrate close: src_err=%v db_err=%v", srcErr, dbErr)
		}
	}()

	if err := m.Migrate(beforeTightenCheck); err != nil {
		t.Fatalf("migrate to version %d: %v", beforeTightenCheck, err)
	}
	requireRatioAccepted(t, ctx, sqlDB, 1, 3)
	requireRatioAccepted(t, ctx, sqlDB, 19, 20)
	requireRatioAccepted(t, ctx, sqlDB, 20, 21)
	requireRatioRejected(t, ctx, sqlDB, 1, 101)

	if err := m.Migrate(afterTightenCheck); err != nil {
		t.Fatalf("migrate to version %d: %v", afterTightenCheck, err)
	}
	requireRatioRejected(t, ctx, sqlDB, 1, 3)
	requireRatioRejected(t, ctx, sqlDB, 20, 21)
	requireRatioAccepted(t, ctx, sqlDB, 4, 5)
}

// A new user per call avoids ON CONFLICT interference in the PK-keyed 1:1 table.
func insertRatioPref(t *testing.T, ctx context.Context, sqlDB *sql.DB, num, den int) error {
	t.Helper()
	userID := insertRLSAuthUser(t, ctx, sqlDB)
	_, err := sqlDB.ExecContext(ctx, `
		INSERT INTO public.user_preferences (user_id, new_card_ratio_num, new_card_ratio_den)
		VALUES ($1, $2, $3)
	`, userID, num, den)
	return err
}

func requireRatioAccepted(t *testing.T, ctx context.Context, sqlDB *sql.DB, num, den int) {
	t.Helper()
	if err := insertRatioPref(t, ctx, sqlDB, num, den); err != nil {
		t.Fatalf("expected %d/%d to satisfy the new-card-ratio CHECK: %v", num, den, err)
	}
}

func requireRatioRejected(t *testing.T, ctx context.Context, sqlDB *sql.DB, num, den int) {
	t.Helper()
	if err := insertRatioPref(t, ctx, sqlDB, num, den); err == nil {
		t.Fatalf("expected %d/%d to violate the new-card-ratio CHECK, got no error", num, den)
	}
}
