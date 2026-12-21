package database_test

import (
	"context"
	"testing"

	"backend/internal/database"
)

// Global migrations would race other tests if run in parallel.
func TestStabilityBeforeDownUpRoundtrip(t *testing.T) {
	const (
		beforeStabilityBefore uint = 20260719000000
		afterStabilityBefore  uint = 20260720000000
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
	requireColumnExists(t, ctx, sqlDB, "swipe_records", "stability_before")

	m, err := database.NewMigrateInstanceForTest(testDSN)
	if err != nil {
		t.Fatalf("NewMigrateInstanceForTest: %v", err)
	}
	defer func() {
		if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
			t.Logf("migrate close: src_err=%v db_err=%v", srcErr, dbErr)
		}
	}()

	if err := m.Migrate(beforeStabilityBefore); err != nil {
		t.Fatalf("migrate to version %d: %v", beforeStabilityBefore, err)
	}
	requireColumnMissing(t, ctx, sqlDB, "swipe_records", "stability_before")
	requireColumnExists(t, ctx, sqlDB, "swipe_records", "phase_before")
	requireColumnExists(t, ctx, sqlDB, "swipe_records", "scheduled_days_before")

	if err := m.Migrate(afterStabilityBefore); err != nil {
		t.Fatalf("migrate to version %d: %v", afterStabilityBefore, err)
	}
	requireColumnExists(t, ctx, sqlDB, "swipe_records", "stability_before")
}
