package database_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"

	"backend/internal/database"
)

func insertSwipeRecordWithID(t *testing.T, ctx context.Context, sqlDB *sql.DB, id, userID, cardID, cardgroupID string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := sqlDB.ExecContext(ctx, `
        INSERT INTO public.swipe_records (
            id, user_id, card_id, cardgroup_id, rating, reviewed_at, difficulty,
            due_before, phase_before, stability_before
        )
        VALUES ($1, $2, $3, $4, 3, $5, 5.0, $5, 0, 2.5)
    `, id, userID, cardID, cardgroupID, now); err != nil {
		t.Fatalf("insert swipe record %s: %v", id, err)
	}
}

func insertLegacySwipeRecordWithID(t *testing.T, ctx context.Context, sqlDB *sql.DB, id, userID, cardID, cardgroupID string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := sqlDB.ExecContext(ctx, `
        INSERT INTO public.swipe_records (
            id, user_id, card_id, cardgroup_id, rating, reviewed_at, due, stability, difficulty,
            elapsed_days, scheduled_days, reps, lapses, state, last_review
        )
        VALUES ($1, $2, $3, $4, 3, $5, $5, 2.5, 5.0, 0, 0, 0, 0, 0, $5)
    `, id, userID, cardID, cardgroupID, now); err != nil {
		t.Fatalf("insert legacy swipe record %s: %v", id, err)
	}
}

func countSwipeRecordsByID(t *testing.T, ctx context.Context, sqlDB *sql.DB, id string) int {
	t.Helper()
	var n int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT count(*) FROM public.swipe_records WHERE id = $1`, id).Scan(&n); err != nil {
		t.Fatalf("count swipe record %s: %v", id, err)
	}
	return n
}

// A mistyped orphan predicate could erase every review row while ADD CONSTRAINT still succeeds on an empty table.
// Global migrations would race other tests if run in parallel.
func TestSwipeRecordsCardgroupOrphanCleanupRoundtrip(t *testing.T) {
	const (
		beforeCardgroupFK      uint = 20260720000000
		afterUpdatedAtTriggers uint = 20260723000000
	)

	ctx := context.Background()
	db := openMigratedDB(t)
	// Register the restore first so LIFO cleanup closes the pool before database.Migrate opens its own connection.
	t.Cleanup(func() {
		if err := database.Migrate(testDSN); err != nil {
			t.Errorf("restore latest migration: %v", err)
		}
	})
	t.Cleanup(db.Close)

	sqlDB := sqlDBForTest(t, db)

	ownerID := insertRLSAuthUser(t, ctx, sqlDB)
	// Register after the pool-close cleanup so the deletion runs while the pool is open.
	t.Cleanup(func() {
		if _, err := sqlDB.ExecContext(context.Background(),
			`DELETE FROM auth.users WHERE id = $1`, ownerID); err != nil {
			t.Errorf("cleanup seeded auth user: %v", err)
		}
	})
	cardgroupID := insertRLSCardgroup(t, ctx, sqlDB, ownerID, uniqueName("orphan-cleanup"))
	cardID := insertRLSCard(t, ctx, sqlDB, cardgroupID, uniqueName("orphan-cleanup-front"))

	keepID := uuid.NewString()
	insertSwipeRecordWithID(t, ctx, sqlDB, keepID, ownerID, cardID, cardgroupID)

	m, err := database.NewMigrateInstanceForTest(testDSN)
	if err != nil {
		t.Fatalf("NewMigrateInstanceForTest: %v", err)
	}
	defer func() {
		if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
			t.Logf("migrate close: src_err=%v db_err=%v", srcErr, dbErr)
		}
	}()

	if err := m.Migrate(beforeCardgroupFK); err != nil {
		t.Fatalf("migrate to version %d: %v", beforeCardgroupFK, err)
	}
	if got := countSwipeRecordsByID(t, ctx, sqlDB, keepID); got != 1 {
		t.Fatalf("legitimate swipe record count after down migration = %d, want 1", got)
	}

	// A dangling cardgroup_id can only be inserted while the foreign key is absent.
	orphanID := uuid.NewString()
	orphanCardgroupID := uuid.NewString()
	insertLegacySwipeRecordWithID(t, ctx, sqlDB, orphanID, ownerID, cardID, orphanCardgroupID)
	if got := countSwipeRecordsByID(t, ctx, sqlDB, orphanID); got != 1 {
		t.Fatalf("orphan swipe record count before up migration = %d, want 1", got)
	}

	if err := m.Migrate(afterUpdatedAtTriggers); err != nil {
		t.Fatalf("migrate to version %d: %v", afterUpdatedAtTriggers, err)
	}
	if got := countSwipeRecordsByID(t, ctx, sqlDB, keepID); got != 1 {
		t.Fatalf("legitimate swipe record count after up migration = %d, want 1 (orphan cleanup deleted a non-orphan row)", got)
	}
	if got := countSwipeRecordsByID(t, ctx, sqlDB, orphanID); got != 0 {
		t.Fatalf("orphan swipe record count after up migration = %d, want 0 (orphan cleanup did not run)", got)
	}
}
