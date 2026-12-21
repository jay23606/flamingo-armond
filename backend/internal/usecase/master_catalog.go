package usecase

import (
	"context"
	"strconv"

	"backend/internal/auth"
	"backend/internal/domain"
	"backend/internal/repository"
)

type MasterCatalogRepository interface {
	FindPublishedPage(
		ctx context.Context,
		after *repository.MasterCatalogCursor,
		first int,
		search *string,
	) ([]*repository.MasterCatalogItem, error)
	CountPublished(ctx context.Context, search *string) (int64, error)
	FindPublishedByID(ctx context.Context, id string) (*domain.MasterCardgroup, error)

	FindByID(ctx context.Context, id string) (*domain.MasterCardgroup, error)
	FindPageAnyStatus(
		ctx context.Context,
		after *repository.MasterCatalogCursor,
		first int,
		search *string,
	) ([]*repository.MasterCatalogItem, error)
	CountAnyStatus(ctx context.Context, search *string) (int64, error)
	CountCards(ctx context.Context, masterCardgroupID string) (int64, error)
	Create(ctx context.Context, m *domain.MasterCardgroup) error
	Update(ctx context.Context, id string, patch repository.MasterCardgroupUpdate) (*domain.MasterCardgroup, error)
	Delete(ctx context.Context, id string) error
	FindByIDForUpdateTx(ctx context.Context, tx repository.Tx, id string) (*domain.MasterCardgroup, error)
	SaveLifecycleTx(ctx context.Context, tx repository.Tx, m *domain.MasterCardgroup) (*domain.MasterCardgroup, error)
	CountCardsTx(ctx context.Context, tx repository.Tx, masterCardgroupID string) (int64, error)
}

var masterCatalogOrdering = cursorOrderingOf(repository.MasterCatalogPageOrder)

type MasterCatalogConnectionInput struct {
	First  *int
	After  *string
	Search *string
}

type MasterCatalogItem struct {
	Cardgroup *domain.MasterCardgroup
	CardCount int64
}

type masterDeckUsecaseFacade interface {
	CopyMasterToUserUsecase
	SeedForNewUserUsecase
	MergeMasterIntoCardgroupUsecase
	PreviewMergeMasterIntoCardgroupUsecase
}

type MasterCatalogUsecase interface {
	ListPublishedConnection(ctx context.Context, in MasterCatalogConnectionInput) (*Connection[*MasterCatalogItem], error)
	FindPublishedMaster(ctx context.Context, id string) (*MasterWithCount, error)
	ImportMaster(ctx context.Context, masterID string) (ImportMasterOutcome, error)
	MergeMaster(ctx context.Context, masterID string, cardgroupID domain.CardgroupID) (MergeMasterOutcome, error)
	PreviewMergeMaster(ctx context.Context, masterID string, cardgroupID domain.CardgroupID) (PreviewMergeOutcome, error)
	SeedDefaultStarters(ctx context.Context) ([]*domain.Cardgroup, error)

	AdminMaster(ctx context.Context, id string) (*MasterWithCount, error)
	ListAdminConnection(ctx context.Context, in MasterCatalogConnectionInput) (*Connection[*MasterCatalogItem], error)
	CreateMaster(ctx context.Context, in CreateMasterInput) (CreateMasterOutcome, error)
	UpdateMaster(ctx context.Context, id string, in UpdateMasterInput) (UpdateMasterOutcome, error)
	PublishMaster(ctx context.Context, id string) (PublishMasterOutcome, error)
	UnpublishMaster(ctx context.Context, id string) (*MasterWithCount, error)
	DeleteMaster(ctx context.Context, id string) error
}

type masterCatalogUsecase struct {
	clock     Clock
	gate      publishedMasterGate
	tx        repository.TxRunner
	repo      MasterCatalogRepository
	deckUC    masterDeckUsecaseFacade
	adminGate *AdminGate
}

func NewMasterCatalogUsecase(tx repository.TxRunner, repo MasterCatalogRepository, deckUC masterDeckUsecaseFacade, adminGate *AdminGate) MasterCatalogUsecase {
	if repo == nil {
		panic("usecase: master catalog: repo is required")
	}
	if deckUC == nil {
		panic("usecase: master catalog: deckUC is required")
	}
	if adminGate == nil {
		panic("usecase: master catalog: adminGate is required")
	}
	return &masterCatalogUsecase{clock: systemClock{}, tx: tx, repo: repo, gate: newPublishedMasterGate(repo), deckUC: deckUC, adminGate: adminGate}
}

type masterCatalogPageFetch func(
	ctx context.Context,
	after *repository.MasterCatalogCursor,
	first int,
	search *string,
) ([]*repository.MasterCatalogItem, error)

func (u *masterCatalogUsecase) ListPublishedConnection(
	ctx context.Context, in MasterCatalogConnectionInput,
) (*Connection[*MasterCatalogItem], error) {
	return u.listMasterCatalogCore(ctx, in, true, "usecase: master catalog: find published page",
		func(ctx context.Context) error {
			return requireCallerSub(auth.UserFrom(ctx))
		},
		u.repo.FindPublishedPage, u.repo.CountPublished,
	)
}

func (u *masterCatalogUsecase) listMasterCatalogCore(
	ctx context.Context,
	in MasterCatalogConnectionInput,
	publishedOnly bool,
	opPrefix string,
	gate func(context.Context) error,
	fetch masterCatalogPageFetch,
	count func(context.Context, *string) (int64, error),
) (*Connection[*MasterCatalogItem], error) {
	if err := gate(ctx); err != nil {
		return nil, err
	}

	first, err := resolveRelayPage(in.First, in.After, resolveStandardPageSize)
	if err != nil {
		return nil, err
	}

	after, err := u.resolveMasterCatalogCursor(ctx, in.After, "after", publishedOnly)
	if err != nil {
		return nil, err
	}

	search := normalizeSearch(in.Search)

	return buildConnection(first, after != nil, connectionSpec[*MasterCatalogItem]{
		ordering: masterCatalogOrdering,
		id:       func(it *MasterCatalogItem) string { return it.Cardgroup.ID },
		orderKey: func(item *MasterCatalogItem) (id, key string, ok bool) {
			if item == nil || item.Cardgroup == nil {
				return "", "", false
			}
			return item.Cardgroup.ID, masterCatalogOrderKey(item.Cardgroup), true
		},
	}, func(want int) ([]*MasterCatalogItem, error) {
		rows, e := fetch(ctx, after, want, search)
		if e != nil {
			return nil, wrapInfraErr(e, opPrefix)
		}
		out := make([]*MasterCatalogItem, len(rows))
		for i, r := range rows {
			out[i] = &MasterCatalogItem{Cardgroup: r.Cardgroup, CardCount: r.CardCount}
		}
		return out, nil
	}, func(ctx context.Context) (int64, error) {
		total, err := count(ctx, search)
		if err != nil {
			return 0, wrapInfraErr(err, opPrefix+": count")
		}
		return total, nil
	})
}

func masterCatalogOrderKey(mcg *domain.MasterCardgroup) string {
	return strconv.Itoa(mcg.SortOrder)
}

func applyMasterCatalogOrderKey(c *repository.MasterCatalogCursor, key string) error {
	n, err := decodeIntOrderKey(key)
	if err != nil {
		return err
	}
	c.SortOrder = &n
	return nil
}

// Admin edits between requests must not move the v2 cursor bookmark.
// Even a self-contained cursor must pass the visibility check to avoid exposing hidden decks.
func (u *masterCatalogUsecase) resolveMasterCatalogCursor(
	ctx context.Context,
	cursorStr *string,
	field string,
	publishedOnly bool,
) (*repository.MasterCatalogCursor, error) {
	find := u.repo.FindByID
	if publishedOnly {
		find = u.repo.FindPublishedByID
	}
	return resolveHydratedCursor(ctx, cursorStr, field, cursorHydration[*domain.MasterCardgroup, repository.MasterCatalogCursor]{
		ordering: masterCatalogOrdering,
		find:     find,
		newCursor: func(id string) *repository.MasterCatalogCursor {
			return &repository.MasterCatalogCursor{ID: id}
		},
		applyKey: applyMasterCatalogOrderKey,
		fromRow: func(c *repository.MasterCatalogCursor, mcg *domain.MasterCardgroup) {
			value := mcg.SortOrder
			c.SortOrder = &value
		},
		infraWrap: "usecase: master catalog: hydrate cursor",
	})
}

func (u *masterCatalogUsecase) FindPublishedMaster(ctx context.Context, id string) (*MasterWithCount, error) {
	if err := requireCallerSub(auth.UserFrom(ctx)); err != nil {
		return nil, err
	}
	deck, notFound, err := u.gate.verify(ctx, id, "usecase: master catalog: find published master")
	if err != nil {
		return nil, err
	}
	if notFound {
		return nil, nil // Do not reveal whether a hidden deck exists.
	}
	count, err := u.repo.CountCards(ctx, id)
	if err != nil {
		return nil, wrapInfraErr(err, "usecase: master catalog: find published master: count cards")
	}
	return &MasterWithCount{Master: deck, CardCount: count}, nil
}
