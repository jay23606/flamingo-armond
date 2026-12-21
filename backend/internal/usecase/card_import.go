package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rotisserie/eris"

	"backend/internal/auth"
	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/textdic"
	"backend/internal/usecase/ucerr"
)

type CardImportCardRepository interface {
	UpsertManyTx(ctx context.Context, tx repository.Tx, cards []*domain.Card) (repository.UpsertManyTxResult, error)
}

type CardImportUsecase interface {
	Import(ctx context.Context, input ImportCardsInput) (ImportCardsOutput, error)
	Validate(ctx context.Context, payload string) (ValidateCardImportOutcome, error)
}

type ImportCardsInput struct {
	CardgroupID string
	Payload     string
}

type CardImportErrorKind string

const (
	CardImportErrKindHard         CardImportErrorKind = "HARD"
	CardImportErrKindFrontOnly    CardImportErrorKind = "FRONT_ONLY"
	CardImportErrKindBackOnly     CardImportErrorKind = "BACK_ONLY"
	CardImportErrKindUnrecognized CardImportErrorKind = "UNRECOGNIZED"
	CardImportErrKindDuplicate    CardImportErrorKind = "DUPLICATE"
)

func (k CardImportErrorKind) IsSoftSkip() bool {
	return k == CardImportErrKindFrontOnly || k == CardImportErrKindBackOnly
}

// A separate error type keeps the resolver layer independent of textdic.
// Messages are for display, so callers must classify errors by Kind.
type CardImportError struct {
	Line    int
	Message string
	Kind    CardImportErrorKind
	Snippet string
	Front   string
	Back    string
}

type ParsedCard struct {
	Front string
	Back  string
	Line  int
}

type ValidateCardImportOutcome struct {
	Valid       bool
	ParsedCards []ParsedCard
	Errors      []CardImportError
}

type ImportCardsOutput struct {
	Inserted int64
	Updated  int64
	Errors   []CardImportError
}

const cardImportParsedRowCap = 5000

// Even 1 MiB of decoded text can contain tens of thousands of entries.
const cardImportPayloadByteCap = 1 << 20

type cardImportUsecase struct {
	clock             Clock
	cardgroupRepo     CardgroupOwnershipFinder
	cardRepo          CardImportCardRepository
	tx                repository.TxRunner
	processCardImport func(string) ([]textdic.ParsedWord, []textdic.ValidationError, error)
}

// Database-free tests pass nil for cardRepo and tx.
// In production a nil runner would pass a nil transaction handle to GORM and cause a panic.
func NewCardImportUsecase(cardgroupRepo CardgroupOwnershipFinder, cardRepo CardImportCardRepository, tx repository.TxRunner) *cardImportUsecase {
	if cardgroupRepo == nil {
		panic("usecase: card import: cardgroupRepo is required")
	}
	return &cardImportUsecase{tx: tx, clock: systemClock{}, cardgroupRepo: cardgroupRepo, cardRepo: cardRepo, processCardImport: textdic.Process}
}

func (u *cardImportUsecase) Validate(ctx context.Context, payload string) (ValidateCardImportOutcome, error) {
	if err := requireCallerSub(auth.UserFrom(ctx)); err != nil {
		return ValidateCardImportOutcome{}, err
	}

	words, parseErrs, v, err := decodeAndParseImportPayload(payload, u.processCardImport, "usecase: card import validate")
	if err != nil {
		return ValidateCardImportOutcome{}, err
	}
	if v != nil {
		return ValidateCardImportOutcome{Valid: false, Errors: []CardImportError{{Line: v.Line, Message: v.Message, Kind: CardImportErrKindHard}}}, nil
	}

	errs, err := cardImportErrorsFromTextdic(parseErrs)
	if err != nil {
		return ValidateCardImportOutcome{}, err
	}
	_, caps := validateImportRows(words)
	for _, v := range caps {
		errs = append(errs, CardImportError{Line: v.Line, Message: v.Message, Kind: CardImportErrKindHard})
	}
	// Sending an oversized preview wastes memory and bandwidth because the row cap precludes per-row checks.
	if len(words) > cardImportParsedRowCap {
		return ValidateCardImportOutcome{Valid: false, Errors: errs}, nil
	}
	parsed := make([]ParsedCard, 0, len(words))
	for _, w := range words {
		parsed = append(parsed, ParsedCard{Front: w.Front, Back: w.Back, Line: w.Line})
	}
	return ValidateCardImportOutcome{
		Valid:       len(errs) == 0 && len(parsed) > 0,
		ParsedCards: parsed,
		Errors:      errs,
	}, nil
}

func (u *cardImportUsecase) Import(ctx context.Context, input ImportCardsInput) (ImportCardsOutput, error) {
	caller := auth.UserFrom(ctx)
	if err := requireCallerSub(caller); err != nil {
		return ImportCardsOutput{}, err
	}

	if input.CardgroupID == "" {
		return ImportCardsOutput{}, ucerr.NewValidationError("cardgroupId", "cardgroupId is required")
	}
	if err := authorizeCardgroupOrBadInput(ctx, u.cardgroupRepo, domain.CardgroupID(input.CardgroupID), domain.UserID(caller.Sub)); err != nil {
		return ImportCardsOutput{}, err
	}

	res, err := runCardImport(ctx, input.Payload, cardImportPipeline[*domain.Card]{
		now:       u.clock.Now().UTC(),
		wrap:      "usecase: card import",
		process:   u.processCardImport,
		dedupeKey: identityKey,
		newRow: func(front, back domain.CardText, now time.Time) (*domain.Card, error) {
			return domain.NewCardFromValidated(domain.CardgroupID(input.CardgroupID), front, back, 0, now)
		},
		tx: u.tx,
		upsert: func(ctx context.Context, tx repository.Tx, cards []*domain.Card) (repository.UpsertManyTxResult, error) {
			return u.cardRepo.UpsertManyTx(ctx, tx, cards)
		},
		translateTxErr: translateCardCardgroupNotFound,
	})
	if err != nil {
		return ImportCardsOutput{}, err
	}
	return ImportCardsOutput(res), nil
}

func cardImportErrorKindFromSkipKind(k textdic.SkipKind) (CardImportErrorKind, error) {
	switch k {
	case textdic.SkipKindHard:
		return CardImportErrKindHard, nil
	case textdic.SkipKindFrontOnly:
		return CardImportErrKindFrontOnly, nil
	case textdic.SkipKindBackOnly:
		return CardImportErrKindBackOnly, nil
	case textdic.SkipKindUnrecognized:
		return CardImportErrKindUnrecognized, nil
	default:
		return "", eris.Errorf("usecase: card import: unmapped textdic skip kind %d (%s)", k, k)
	}
}

func cardImportErrorsFromTextdic(errs []textdic.ValidationError) ([]CardImportError, error) {
	out := make([]CardImportError, 0, len(errs))
	for _, e := range errs {
		kind, err := cardImportErrorKindFromSkipKind(e.Kind)
		if err != nil {
			return nil, err
		}
		out = append(out, CardImportError{
			Line:    e.Line,
			Message: e.Message,
			Kind:    kind,
			Snippet: e.Snippet,
		})
	}
	return out, nil
}

type capViolation struct {
	Line    int
	Field   string
	Message string
}

// Reusing validated text avoids a second grapheme scan per row.
type validatedCard struct {
	front domain.CardText
	back  domain.CardText
}

func validateImportPayloadSize(decodedBytes int) *capViolation {
	if decodedBytes <= cardImportPayloadByteCap {
		return nil
	}
	return &capViolation{Line: 0, Field: "payload", Message: fmt.Sprintf("payload exceeds %d bytes", cardImportPayloadByteCap)}
}

// Per-row errors are only actionable once the batch fits the row cap.
func validateImportRows(words []textdic.ParsedWord) ([]validatedCard, []capViolation) {
	if len(words) > cardImportParsedRowCap {
		return nil, []capViolation{{Line: 0, Field: "payload", Message: fmt.Sprintf("payload exceeds %d row cap", cardImportParsedRowCap)}}
	}
	validated := make([]validatedCard, len(words))
	var out []capViolation
	for i, w := range words {
		front, ferr := domain.ParseCardFront(w.Front)
		back, berr := domain.ParseCardBack(w.Back)
		for _, err := range []error{ferr, berr} {
			if err == nil {
				continue
			}
			if v, ok := errors.AsType[*ucerr.ValidationError](translateCardErr(err)); ok {
				out = append(out, capViolation{Line: w.Line, Field: v.Field, Message: v.Message})
			}
		}
		validated[i] = validatedCard{front: front, back: back}
	}
	return validated, out
}
