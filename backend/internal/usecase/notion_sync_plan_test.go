package usecase

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/domain"
	"backend/internal/textdic"
)

// testSyncNow is the fixed timestamp injected in place of a clock.
var testSyncNow = time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)

const testPlanCardgroupID = "mcg-plan"

// hasKeepFront reports whether front is in the plan's keep-set, applying the
// same case-insensitive key the diff-prune step uses.
func hasKeepFront(plan notionSyncPlan, front string) bool {
	_, ok := plan.KeepFronts[domain.CardText(front).MatchKey()]
	return ok
}

func TestComputeSyncPlan_Property_MatchesRules(t *testing.T) {
	t.Parallel()
	pageID := rapid.SampledFrom([]string{"page-1", "page-2", "page-3"})
	invalidText := rapid.SampledFrom([]string{"", strings.Repeat("x", 501)})
	type expectedSkip struct {
		position int
		field    string
	}

	rapid.Check(t, func(t *rapid.T) {
		words := genImportWords().Draw(t, "words")
		skippedPages := rapid.IntRange(0, 2).Draw(t, "skippedPages")
		rows := make([]ParsedRow, len(words))
		var valid []textdic.ParsedWord
		var wantSkips []expectedSkip
		for i, w := range words {
			invalidFront := rapid.Bool().Draw(t, "invalidFront")
			invalidBack := rapid.Bool().Draw(t, "invalidBack")
			if invalidFront {
				w.Front = invalidText.Draw(t, "invalidFrontText")
			}
			if invalidBack {
				w.Back = invalidText.Draw(t, "invalidBackText")
			}
			rows[i] = ParsedRow{Front: w.Front, Back: w.Back, Line: w.Line, SourcePageID: pageID.Draw(t, "page")}
			// The front fails first if both sides are invalid.
			switch {
			case invalidFront:
				wantSkips = append(wantSkips, expectedSkip{position: i, field: "front"})
			case invalidBack:
				wantSkips = append(wantSkips, expectedSkip{position: i, field: "back"})
			default:
				valid = append(valid, w)
			}
		}
		kept, droppedLines := expectedImportWords(valid, citextImportKey)
		wantRows := make([]ParsedRow, 0, len(kept))
		wantKeys := make(map[string]struct{})
		for _, w := range kept {
			wantRows = append(wantRows, rows[w.Line-1])
			wantKeys[citextImportKey(w.Front)] = struct{}{}
		}

		plan := computeSyncPlan(rows, nil, skippedPages, testPlanCardgroupID, testSyncNow)
		require.Equal(t, wantRows, plan.Rows)
		require.Len(t, plan.Cards, len(kept))
		for i, w := range kept {
			card := plan.Cards[i]
			require.Equal(t, w.Front, string(card.Front))
			require.Equal(t, w.Back, string(card.Back))
			require.Equal(t, w.Line-1, card.Position)
			require.Equal(t, testPlanCardgroupID, card.MasterCardgroupID)
			require.Equal(t, testSyncNow, card.CreatedAt)
		}
		require.Equal(t, wantKeys, plan.KeepFronts)

		require.Len(t, plan.DomainSkips, len(wantSkips))
		for i, want := range wantSkips {
			skip := plan.DomainSkips[i]
			row := rows[want.position]
			require.Equal(t, want.position, skip.Position)
			require.Equal(t, row.Line, skip.Diagnostic.Line)
			require.Equal(t, row.Front, skip.Diagnostic.Front)
			require.Equal(t, CardImportErrKindHard, skip.Diagnostic.Kind)
			require.NotEmpty(t, skip.Diagnostic.Message)
			require.Error(t, skip.Reason)
			require.Equal(t, want.field, masterRowErrorField(skip.Reason))
		}
		require.Equal(t, len(kept) == 0 && len(wantSkips) > 0, plan.NothingValidToPersist())
		require.Equal(t, skippedPages, plan.SkippedPages)
		require.Equal(t, skippedPages == 0, plan.PruneSafe())

		var lines []int
		for _, d := range plan.ParseErrors {
			require.Equal(t, CardImportErrKindDuplicate, d.Kind)
			require.Contains(t, droppedLines, d.Line)
			row := rows[d.Line-1]
			require.Equal(t, row.Front, d.Front)
			require.Equal(t, row.Back, d.Back)
			lines = append(lines, d.Line)
		}
		require.ElementsMatch(t, droppedLines, lines)
	})
}

// TestComputeSyncPlan_EmptyInput pins the empty plan: no rows means nothing to
// upsert and an empty keep-set, but NothingValidToPersist must stay false — the
// empty payload is the grammar-skip short-circuit's business, and reporting it
// as a domain-validation wipe would attribute the wrong cause.
func TestComputeSyncPlan_EmptyInput(t *testing.T) {
	t.Parallel()

	plan := computeSyncPlan(nil, nil, 0, testPlanCardgroupID, testSyncNow)

	if len(plan.Rows) != 0 || len(plan.Cards) != 0 || len(plan.DomainSkips) != 0 {
		t.Fatalf("plan = %+v, want empty rows, cards and skips", plan)
	}
	if len(plan.KeepFronts) != 0 {
		t.Fatalf("len(plan.KeepFronts) = %d, want 0", len(plan.KeepFronts))
	}
	if plan.NothingValidToPersist() {
		t.Error("NothingValidToPersist() = true, want false (an empty payload is not a wipe)")
	}
}

func TestComputeSyncPlan_InvalidLaterDuplicateKeepsValidRow(t *testing.T) {
	t.Parallel()

	rows := []ParsedRow{
		{Front: "Drive", Back: "operate a car", Line: 1},
		{Front: "drive", Back: strings.Repeat("x", 501), Line: 2},
	}
	plan := computeSyncPlan(rows, nil, 0, testPlanCardgroupID, testSyncNow)

	if len(plan.Cards) != 1 || plan.Cards[0].Front != "Drive" {
		t.Errorf("plan.Cards = %+v, want one card for Drive", plan.Cards)
	}
	if !hasKeepFront(plan, "drive") {
		t.Error("plan.KeepFronts is missing drive")
	}
	if len(plan.ParseErrors) != 0 {
		t.Errorf("plan.ParseErrors = %+v, want no diagnostics", plan.ParseErrors)
	}
	if len(plan.Rows) != 1 || plan.Rows[0].Line != 1 {
		t.Error("plan.Rows should contain only the first row")
	}
	if len(plan.DomainSkips) != 1 || plan.DomainSkips[0].Position != 1 {
		t.Error("plan.DomainSkips should contain only the second row")
	}
}
