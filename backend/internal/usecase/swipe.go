package usecase

import (
	"context"
	"errors"
	"log/slog"

	"github.com/rotisserie/eris"

	"backend/internal/auth"
	"backend/internal/domain"
	"backend/internal/domain/service"
	"backend/internal/repository"
)

type CardRepoForSwipe interface {
	LockSwipeTargetTx(ctx context.Context, tx repository.Tx, cardID string, cardgroupID domain.CardgroupID, ownerID domain.UserID) (repository.SwipeTarget, error)
}

type CardgroupRepoForSwipe interface {
	FindByID(ctx context.Context, id string) (*domain.Cardgroup, error)
}

type SwipeRecordRepoForSwipe interface {
	SaveReviewTx(ctx context.Context, tx repository.Tx, review domain.CardReview) error
}

type UserCardFSRSRepoForSwipe interface {
	FindByUserAndCardIDsTx(ctx context.Context, tx repository.Tx, userID string, cardIDs []string) (map[string]*domain.UserCardFSRS, error)
}

// SwipeUsecase processes a single card swipe and advances the FSRS schedule.
// A swipe the learn queue would not serve now is accepted and ignored: a repeat
// within the same JST learn day or without FSRS scheduling credit, or a rating for
// a card due at or after the end of the current JST learn day. Nothing is written
// and the normal success outcome is still returned.
type SwipeUsecase interface {
	HandleSwipe(ctx context.Context, in HandleSwipeInput) (HandleSwipeOutcome, error)
}

type swipeUsecase struct {
	cardRepo      CardRepoForSwipe
	cardgroupRepo CardgroupRepoForSwipe
	swipeRepo     SwipeRecordRepoForSwipe
	userFSRSRepo  UserCardFSRSRepoForSwipe
	scheduler     domain.FSRSScheduler
	tx            txRunner
	clock         Clock
	logger        *slog.Logger
}

type HandleSwipeInput struct {
	CardID      string
	CardgroupID domain.CardgroupID
	// Rating is the raw, unvalidated value, parsed by domain.RatingFromSwipe.
	Rating int
}

type SwipeOutput struct {
	// CardID identifies the swiped card using its stored ID. It is set for a recorded swipe and for an
	// ignored one alike.
	CardID string
}

// HandleSwipeOutcome is the result of SwipeUsecase.HandleSwipe. Exactly one of
// Swipe or Validation is non-nil on a nil-error return.
//   - Swipe holds the success result (the swiped card id).
//   - Validation holds field-level user-input errors: invalid rating, an unknown card, or
//     an unknown cardgroup. Validation.Field will be one of "rating", "cardId", or "cardgroupId".
//   - Authorization failures (caller does not own the cardgroup) and infrastructure errors
//     travel on the error channel, not on Validation.
type HandleSwipeOutcome struct {
	Swipe      *SwipeOutput
	Validation *InputValidationInfo
}

func NewSwipeUsecase(
	db repository.Tx,
	cardRepo CardRepoForSwipe,
	cardgroupRepo CardgroupRepoForSwipe,
	swipeRepo SwipeRecordRepoForSwipe,
	scheduler *service.FSRSScheduler,
	userCardFSRSRepo UserCardFSRSRepoForSwipe,
	logger *slog.Logger,
) SwipeUsecase {
	if logger == nil {
		panic("usecase: swipe: logger is required")
	}
	if scheduler == nil {
		scheduler = service.NewFSRSScheduler()
	}
	uc := &swipeUsecase{
		cardRepo:      cardRepo,
		cardgroupRepo: cardgroupRepo,
		swipeRepo:     swipeRepo,
		userFSRSRepo:  userCardFSRSRepo,
		scheduler:     scheduler,
		clock:         systemClock{},
		logger:        logger,
	}
	uc.tx = newTxRunner(db)
	return uc
}

func NewSwipeUsecaseWithTx(
	cardRepo CardRepoForSwipe,
	cardgroupRepo CardgroupRepoForSwipe,
	swipeRepo SwipeRecordRepoForSwipe,
	scheduler *service.FSRSScheduler,
	tx txRunner,
	userCardFSRSRepo UserCardFSRSRepoForSwipe,
	logger *slog.Logger,
) SwipeUsecase {
	uc := NewSwipeUsecase(nil, cardRepo, cardgroupRepo, swipeRepo, scheduler, userCardFSRSRepo, logger).(*swipeUsecase)
	uc.tx = tx
	return uc
}

func (u *swipeUsecase) HandleSwipe(ctx context.Context, in HandleSwipeInput) (HandleSwipeOutcome, error) {
	user := auth.UserFrom(ctx)
	if err := requireCallerSub(user); err != nil {
		return HandleSwipeOutcome{}, err
	}
	rating, err := domain.RatingFromSwipe(in.Rating)
	if err != nil {
		// Use a plain user-facing message; err.Error() carries an internal layer
		// prefix ("rating: unknown swipe rating N") that is not appropriate on the wire.
		return HandleSwipeOutcome{Validation: NewInputValidationInfo("rating", "unknown swipe rating")}, nil
	}
	if u.userFSRSRepo == nil {
		return HandleSwipeOutcome{}, eris.New("usecase: swipe: user card fsrs repository is not configured")
	}
	var card repository.SwipeTarget
	var targetMissing bool
	err = runInTx(ctx, u.tx, func(tx repository.Tx) error {
		var err error
		card, err = u.cardRepo.LockSwipeTargetTx(ctx, tx, in.CardID, in.CardgroupID, domain.UserID(user.Sub))
		if err != nil {
			targetMissing = errors.Is(err, repository.ErrNotFound)
			return wrapInfraErr(err, "usecase: swipe: find card by id")
		}

		// A joined schedule can be stale after waiting for the card lock because
		// PostgreSQL rechecks only locked rows. A separate READ COMMITTED statement
		// sees the schedule committed by the previous reviewer.
		now := u.clock.Now().UTC()
		byCardID, err := u.userFSRSRepo.FindByUserAndCardIDsTx(ctx, tx, user.Sub, []string{card.CardID})
		if err != nil {
			return wrapInfraErr(err, "usecase: swipe: find user-card fsrs")
		}
		existing := byCardID[card.CardID]
		review, err := domain.ReviewCard(u.scheduler, existing, domain.ReviewInput{
			UserID:      domain.UserID(user.Sub),
			CardID:      card.CardID,
			CardgroupID: card.CardgroupID,
			Rating:      rating,
			Now:         now,
		})
		if err != nil {
			return eris.Wrap(err, "usecase: swipe: review card")
		}
		switch review.Admission {
		case domain.ReviewIgnoredRepeat:
			u.logger.InfoContext(ctx, "swipe: repeat review ignored",
				"card_id", card.CardID,
				"learn_day_start", domain.StartOfLearnDay(now),
				"last_review", existing.State.LastReview,
			)
			return nil
		case domain.ReviewIgnoredNotDue:
			u.logger.InfoContext(ctx, "swipe: not-due review ignored",
				"card_id", card.CardID,
				"learn_day_end", domain.EndOfLearnDay(now),
				"due", existing.State.Due,
			)
			return nil
		case domain.ReviewAccepted:
		}

		if err := u.swipeRepo.SaveReviewTx(ctx, tx, review); err != nil {
			return wrapInfraErr(err, "usecase: swipe: save review")
		}
		return nil
	})
	if targetMissing {
		// Classify a miss after rollback, checking ownership before revealing card existence.
		if err := authorizeCardgroupOrBadInput(ctx, u.cardgroupRepo, in.CardgroupID, domain.UserID(user.Sub)); err != nil {
			info, err := liftValidationErr(err)
			return HandleSwipeOutcome{Validation: info}, err
		}
		return HandleSwipeOutcome{Validation: NewInputValidationInfo("cardId", "card not found")}, nil
	}
	if err != nil {
		return HandleSwipeOutcome{}, err
	}
	return HandleSwipeOutcome{Swipe: &SwipeOutput{CardID: card.CardID}}, nil
}
