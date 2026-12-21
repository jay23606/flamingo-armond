package resolver

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/graph/model"
	"backend/internal/cursor"
	"backend/internal/domain"
	"backend/internal/usecase"
)

func strPtr(s string) *string { return &s }

// The status field must still serialize when the domain status is unknown.
func TestToMasterCardgroupStatusModel(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   domain.MasterCardgroupStatus
		want model.MasterCardgroupStatus
	}{
		{"published", domain.MasterStatusPublished, model.MasterCardgroupStatusPublished},
		{"draft", domain.MasterStatusDraft, model.MasterCardgroupStatusDraft},
		{"unknown falls back to empty enum", domain.MasterCardgroupStatus("archived"), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, toMasterCardgroupStatusModel(tc.in))
		})
	}
}

func TestToMasterCardgroupModel_FullMapping(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, 6, 13, 1, 2, 3, 0, time.UTC)
	updated := created.Add(time.Hour)
	item := &usecase.MasterCatalogItem{
		Cardgroup: &domain.MasterCardgroup{
			ID:               "mcg-1",
			Name:             domain.CardgroupName("Starter Deck"),
			Description:      domain.DescriptionFromPtr(strPtr("desc")),
			Version:          3,
			Status:           domain.MasterStatusPublished,
			IsDefaultStarter: true,
			SortOrder:        7,
			CreatedAt:        created,
			UpdatedAt:        updated,
		},
		CardCount: 42,
	}

	got := toMasterCardgroupModel(item)
	require.NotNil(t, got)
	assert.Equal(t, "mcg-1", got.ID)
	assert.Equal(t, "Starter Deck", got.Name)
	assert.Equal(t, strPtr("desc"), got.Description)
	assert.Equal(t, 3, got.Version)
	assert.Equal(t, model.MasterCardgroupStatusPublished, got.Status)
	assert.True(t, got.IsDefaultStarter)
	assert.Equal(t, 7, got.SortOrder)
	assert.Equal(t, 42, got.CardCount)
	assert.Equal(t, created, got.CreatedAt)
	assert.Equal(t, updated, got.UpdatedAt)
}

func TestToMasterCardgroupModel_Nil(t *testing.T) {
	t.Parallel()

	assert.Nil(t, toMasterCardgroupModel(nil))
	assert.Nil(t, toMasterCardgroupModel(&usecase.MasterCatalogItem{Cardgroup: nil, CardCount: 1}))
}

func TestToMasterCatalogConnectionModel_Nil(t *testing.T) {
	t.Parallel()

	got := toMasterCatalogConnectionModel(context.Background(), nil)
	require.NotNil(t, got)
	assert.Empty(t, got.Edges)
	require.NotNil(t, got.PageInfo)
	assert.Nil(t, got.PageInfo.StartCursor)
	assert.Nil(t, got.PageInfo.EndCursor)
}

func TestToMasterCatalogConnectionModel_Mapping(t *testing.T) {
	t.Parallel()

	out := &usecase.Connection[*usecase.MasterCatalogItem]{
		Items: []*usecase.MasterCatalogItem{
			{Cardgroup: &domain.MasterCardgroup{ID: "a", Name: domain.CardgroupName("A"), Status: domain.MasterStatusPublished}, CardCount: 1},
			{Cardgroup: &domain.MasterCardgroup{ID: "b", Name: domain.CardgroupName("B"), Status: domain.MasterStatusPublished}, CardCount: 2},
		},
		CountTotal: fixedTotal(9),
		HasNext:    true,
		HasPrev:    false,
		StartCur:   "a",
		EndCur:     "b",
		Ordering:   usecase.PageOrdering{OrderBy: "sort_order", Direction: "ASC"},
		OrderKeys:  map[string]string{"a": "1", "b": "2"},
	}

	got := toMasterCatalogConnectionModel(context.Background(), out)
	require.Len(t, got.Edges, 2)
	// Cursors capture the sort key because admins can change sort_order.
	wantA := cursor.EncodeV2(cursor.Payload{ID: "a", OrderBy: "sort_order", Direction: "ASC", OrderKey: "1"})
	wantB := cursor.EncodeV2(cursor.Payload{ID: "b", OrderBy: "sort_order", Direction: "ASC", OrderKey: "2"})
	assert.Equal(t, wantA, got.Edges[0].Cursor)
	assert.Equal(t, "a", got.Edges[0].Node.ID)
	assert.Equal(t, wantB, got.Edges[1].Cursor)
	assert.Equal(t, 9, mustResolveTotal(t, got.CountTotal))
	assert.True(t, got.PageInfo.HasNextPage)
	assert.False(t, got.PageInfo.HasPreviousPage)
	require.NotNil(t, got.PageInfo.StartCursor)
	assert.Equal(t, wantA, *got.PageInfo.StartCursor)
	require.NotNil(t, got.PageInfo.EndCursor)
	assert.Equal(t, wantB, *got.PageInfo.EndCursor)
}

func TestToMasterCatalogConnectionModel_SkipsNilNode(t *testing.T) {
	t.Parallel()

	out := &usecase.Connection[*usecase.MasterCatalogItem]{
		Items: []*usecase.MasterCatalogItem{
			{Cardgroup: nil, CardCount: 0},
			{Cardgroup: &domain.MasterCardgroup{ID: "b", Name: domain.CardgroupName("B"), Status: domain.MasterStatusPublished}, CardCount: 2},
		},
		CountTotal: fixedTotal(1),
	}

	got := toMasterCatalogConnectionModel(context.Background(), out)
	require.Len(t, got.Edges, 1)
	assert.Equal(t, "b", got.Edges[0].Node.ID)
}
