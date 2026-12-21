package database_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"backend/internal/database"
)

func textLengthCheckClause(t *testing.T, ctx context.Context, sqlDB *sql.DB, table, constraint string) (string, bool) {
	t.Helper()
	var clause string
	err := sqlDB.QueryRowContext(ctx, `
		SELECT pg_get_constraintdef(c.oid)
		FROM pg_constraint c
		JOIN pg_class t ON t.oid = c.conrelid
		JOIN pg_namespace n ON n.oid = t.relnamespace
		WHERE n.nspname = 'public'
		  AND t.relname = $1
		  AND c.conname = $2
	`, table, constraint).Scan(&clause)
	if err == sql.ErrNoRows {
		return "", false
	}
	if err != nil {
		t.Fatalf("query constraint %s.%s: %v", table, constraint, err)
	}
	return clause, true
}

func requireCheckUpperBound(t *testing.T, ctx context.Context, sqlDB *sql.DB, table, constraint, want string) {
	t.Helper()
	clause, ok := textLengthCheckClause(t, ctx, sqlDB, table, constraint)
	if !ok {
		t.Fatalf("constraint %s.%s does not exist", table, constraint)
	}
	if !strings.Contains(clause, want) {
		t.Fatalf("constraint %s.%s = %q, want it to contain %q", table, constraint, clause, want)
	}
}

var widenedTextLengthChecks = []struct {
	table      string
	constraint string
	wantUpper  string
	wantLegacy string
}{
	{"cardgroups", "cardgroups_name_length", "2000", "100"},
	{"cards", "cards_front_length", "10000", "500"},
	{"cards", "cards_back_length", "10000", "500"},
	{"master_cardgroups", "master_cardgroups_name_length", "2000", "100"},
	{"master_cards", "master_cards_front_length", "10000", "500"},
	{"master_cards", "master_cards_back_length", "10000", "500"},
}

// Global migrations would race other tests if run in parallel.
func TestWidenTextLengthChecksDownUpRoundtrip(t *testing.T) {
	const (
		beforeTextLengthChecks uint = 20260721000000
		afterTextLengthChecks  uint = 20260722000000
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
	for _, c := range widenedTextLengthChecks {
		requireCheckUpperBound(t, ctx, sqlDB, c.table, c.constraint, c.wantUpper)
	}

	m, err := database.NewMigrateInstanceForTest(testDSN)
	if err != nil {
		t.Fatalf("NewMigrateInstanceForTest: %v", err)
	}
	defer func() {
		if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
			t.Logf("migrate close: src_err=%v db_err=%v", srcErr, dbErr)
		}
	}()

	if err := m.Migrate(beforeTextLengthChecks); err != nil {
		t.Fatalf("migrate to version %d: %v", beforeTextLengthChecks, err)
	}
	for _, c := range widenedTextLengthChecks {
		requireCheckUpperBound(t, ctx, sqlDB, c.table, c.constraint, c.wantLegacy)
	}

	if err := m.Migrate(afterTextLengthChecks); err != nil {
		t.Fatalf("migrate to version %d: %v", afterTextLengthChecks, err)
	}
	for _, c := range widenedTextLengthChecks {
		requireCheckUpperBound(t, ctx, sqlDB, c.table, c.constraint, c.wantUpper)
	}
}
