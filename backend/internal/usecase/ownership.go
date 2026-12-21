package usecase

import (
	"context"
	"errors"

	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase/ucerr"
)

type CardgroupOwnershipFinder interface {
	FindByID(ctx context.Context, id string) (*domain.Cardgroup, error)
}

func findOwnedCardgroup(
	ctx context.Context,
	repo CardgroupOwnershipFinder,
	id domain.CardgroupID,
	userID domain.UserID,
	notFoundErr error,
) (*domain.Cardgroup, error) {
	cg, err := repo.FindByID(ctx, string(id))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, notFoundErr
		}
		return nil, wrapInfraErr(err, "usecase: authorize cardgroup: find by id")
	}
	if !cg.IsOwnedBy(userID) {
		return nil, ucerr.ErrUnauthenticated
	}
	return cg, nil
}

// Distinct errors expose cardgroup existence, so hiding it relies on UUIDv7's 62 random bits.
func authorizeCardgroupOrBadInput(
	ctx context.Context,
	repo CardgroupOwnershipFinder,
	id domain.CardgroupID,
	userID domain.UserID,
) error {
	_, err := findOwnedCardgroup(ctx, repo, id, userID,
		ucerr.NewValidationError("cardgroupId", "cardgroup not found"))
	return err
}

// After upstream validation, a stale ID must not reveal another user's cardgroup.
func authorizeCardgroupOrUnauthenticated(
	ctx context.Context,
	repo CardgroupOwnershipFinder,
	id domain.CardgroupID,
	userID domain.UserID,
) error {
	_, err := findOwnedCardgroup(ctx, repo, id, userID, ucerr.ErrUnauthenticated)
	return err
}
