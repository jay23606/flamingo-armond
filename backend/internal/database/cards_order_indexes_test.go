package database_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	"backend/internal/database"
)

const cardsListIndex = "idx_cards_cardgroup_id_id"

// TestCardsOrderIndexes_DownUpRoundtrip checks the card list index definition,
// its removal and restoration, and that FindPageByCardgroup can scan it without a Sort.
//
// t.Parallel() is intentionally absent: migrations change global suite state.
func TestCardsOrderIndexes_DownUpRoundtrip(t *testing.T) {
	const (
		beforeIndex uint = 20260927000008
		afterIndex  uint = 20261219000001
	)

	const want = "CREATE INDEX idx_cards_cardgroup_id_id ON public.cards USING btree (cardgroup_id, id)"

	ctx := context.Background()
	db := openMigratedDB(t)
	defer db.Close()
	t.Cleanup(func() {
		if err := database.Migrate(testDSN); err != nil {
			t.Errorf("restore latest migration: %v", err)
		}
	})

	sqlDB := sqlDBForTest(t, db)
	requireCardsListIndex(t, ctx, sqlDB, "HEAD", want)
	requireCardsListPlan(t, ctx, sqlDB)

	m, err := database.NewMigrateInstanceForTest(testDSN)
	if err != nil {
		t.Fatalf("NewMigrateInstanceForTest: %v", err)
	}
	defer func() {
		if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
			t.Logf("migrate close: src_err=%v db_err=%v", srcErr, dbErr)
		}
	}()

	if err := m.Migrate(beforeIndex); err != nil {
		t.Fatalf("migrate to version %d: %v", beforeIndex, err)
	}
	requireCardsListIndex(t, ctx, sqlDB, fmt.Sprint(beforeIndex), "")
	var uniqueIndex string
	if err := sqlDB.QueryRowContext(ctx, `SELECT indexname FROM pg_indexes
		WHERE schemaname = 'public' AND tablename = 'cards' AND indexname = 'uq_cards_cardgroup_front'`).Scan(&uniqueIndex); err != nil {
		t.Fatalf("check uq_cards_cardgroup_front after rollback: %v", err)
	}

	if err := m.Migrate(afterIndex); err != nil {
		t.Fatalf("migrate to version %d: %v", afterIndex, err)
	}
	requireCardsListIndex(t, ctx, sqlDB, fmt.Sprint(afterIndex), want)
	requireCardsListPlan(t, ctx, sqlDB)
}

func requireCardsListIndex(t *testing.T, ctx context.Context, sqlDB *sql.DB, at, want string) {
	t.Helper()
	var got string
	err := sqlDB.QueryRowContext(ctx, `SELECT indexdef FROM pg_indexes
		WHERE schemaname = 'public' AND tablename = 'cards' AND indexname = $1`, cardsListIndex).Scan(&got)
	if want == "" && errors.Is(err, sql.ErrNoRows) {
		return
	}
	if err != nil {
		t.Fatalf("query %s at %s: %v", cardsListIndex, at, err)
	}
	if got != want {
		t.Fatalf("%s at %s = %q, want %q", cardsListIndex, at, got, want)
	}
}

func requireCardsListPlan(t *testing.T, ctx context.Context, sqlDB *sql.DB) {
	t.Helper()
	// Scope the planner settings to this query on the near-empty test table.
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin plan check: %v", err)
	}
	defer tx.Rollback()
	for _, stmt := range []string{`SET LOCAL enable_seqscan = off`, `SET LOCAL enable_sort = off`} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}

	// Keep this first page without search in sync with FindPageByCardgroup
	// and orderClause in repository/card_pagination.go.
	var raw string
	if err := tx.QueryRowContext(ctx, `EXPLAIN (FORMAT JSON)
		SELECT * FROM public.cards WHERE cards.cardgroup_id = $1
		ORDER BY cards.id ASC LIMIT 21`, uuid.NewString()).Scan(&raw); err != nil {
		t.Fatalf("explain query for %s: %v", cardsListIndex, err)
	}

	var plans []struct {
		Plan explainNode `json:"Plan"`
	}
	if err := json.Unmarshal([]byte(raw), &plans); err != nil {
		t.Fatalf("decode explain output %q: %v", raw, err)
	}
	if len(plans) != 1 {
		t.Fatalf("explain returned %d plans, want 1: %q", len(plans), raw)
	}
	plan := plans[0].Plan
	if got := plan.indexScans(); !slices.Contains(got, cardsListIndex) {
		t.Fatalf("index scans = %q, want one on %q", got, cardsListIndex)
	}
	if types := plan.nodeTypes(); slices.Contains(types, "Sort") || slices.Contains(types, "Incremental Sort") {
		t.Fatalf("plan for %s has node types %q, want no sort", cardsListIndex, types)
	}
}
