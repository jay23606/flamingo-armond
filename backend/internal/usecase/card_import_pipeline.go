package usecase

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/rotisserie/eris"

	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/textdic"
	"backend/internal/usecase/ucerr"
)

// Direct struct conversions catch output field mismatches at compile time.
type cardImportResult struct {
	Inserted int64
	Updated  int64
	Errors   []CardImportError
}

// Keeping authorization outside the pipeline makes all access checks visible at each entry point.
type cardImportPipeline[R any] struct {
	now       time.Time
	wrap      string
	process   func(string) ([]textdic.ParsedWord, []textdic.ValidationError, error)
	dedupeKey func(string) string
	newRow    func(front, back domain.CardText, now time.Time) (R, error)
	// GORM panics on upsert if a nil runner supplies a nil transaction handle.
	tx             repository.TxRunner
	upsert         func(ctx context.Context, tx repository.Tx, rows []R) (repository.UpsertManyTxResult, error)
	translateTxErr func(error) error
}

func decodeAndParseImportPayload(
	payload string,
	process func(string) ([]textdic.ParsedWord, []textdic.ValidationError, error),
	wrap string,
) (words []textdic.ParsedWord, parseErrs []textdic.ValidationError, sizeViolation *capViolation, err error) {
	if payload == "" {
		return nil, nil, nil, ucerr.NewValidationError("payload", "payload must not be empty")
	}
	decoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, nil, nil, ucerr.NewValidationError("payload", "payload must be standard base64-encoded text")
	}
	if v := validateImportPayloadSize(len(decoded)); v != nil {
		return nil, nil, v, nil
	}
	if process == nil {
		process = textdic.Process
	}
	words, parseErrs, perr := process(string(decoded))
	if perr != nil {
		return nil, nil, nil, eris.Wrap(perr, wrap+": parse")
	}
	return words, parseErrs, nil, nil
}

func runCardImport[R any](ctx context.Context, payload string, p cardImportPipeline[R]) (cardImportResult, error) {
	words, parseErrs, v, err := decodeAndParseImportPayload(payload, p.process, p.wrap)
	if err != nil {
		return cardImportResult{}, err
	}
	if v != nil {
		return cardImportResult{}, ucerr.NewValidationError(v.Field, v.Message)
	}

	// Validate before deduplication so preview and import check the same rows.
	validated, caps := validateImportRows(words)
	if len(caps) > 0 {
		return cardImportResult{}, ucerr.NewValidationError(caps[0].Field, caps[0].Message)
	}

	mappedErrs, err := cardImportErrorsFromTextdic(parseErrs)
	if err != nil {
		return cardImportResult{}, err
	}

	// The last write must match the survivor chosen by dedupeByKey.
	voByKey := make(map[string]validatedCard, len(words))
	for i, w := range words {
		voByKey[p.dedupeKey(w.Front)] = validated[i]
	}

	deduped, dupErrs := dedupeByKey(words, func(w textdic.ParsedWord) string { return p.dedupeKey(w.Front) }, duplicateFrontDiagnostic)
	words = deduped
	mappedErrs = append(mappedErrs, dupErrs...)

	if len(words) == 0 {
		return cardImportResult{Errors: mappedErrs}, nil
	}

	rows := make([]R, 0, len(words))
	for _, w := range words {
		vc := voByKey[p.dedupeKey(w.Front)]
		row, err := p.newRow(vc.front, vc.back, p.now)
		if err != nil {
			return cardImportResult{}, translateCardErr(err)
		}
		rows = append(rows, row)
	}

	var result repository.UpsertManyTxResult
	if err := runInTx(ctx, p.tx, func(tx repository.Tx) error {
		r, err := p.upsert(ctx, tx, rows)
		if err != nil {
			return eris.Wrap(err, p.wrap+": repo")
		}
		result = r
		return nil
	}); err != nil {
		if p.translateTxErr != nil {
			if translated := p.translateTxErr(err); translated != nil {
				return cardImportResult{}, translated
			}
		}
		if isContextDone(err) {
			return cardImportResult{}, err
		}
		if translated := translateTextLengthViolation(err); translated != nil {
			return cardImportResult{}, translated
		}
		return cardImportResult{}, eris.Wrap(err, p.wrap+": tx")
	}

	return cardImportResult{Inserted: result.Inserted, Updated: result.Updated, Errors: mappedErrs}, nil
}

func identityKey(front string) string { return front }

func duplicateFrontDiagnostic(dropped, survivor textdic.ParsedWord) CardImportError {
	return CardImportError{
		Line:    dropped.Line,
		Message: fmt.Sprintf("duplicated front (%s) was overridden with the new back (%s)", dropped.Front, survivor.Back),
		Kind:    CardImportErrKindDuplicate,
		Front:   dropped.Front,
		Back:    dropped.Back,
	}
}

// PostgreSQL rejects repeated conflict keys in a single ON CONFLICT DO UPDATE statement (SQLSTATE 21000).
// Conflict keys must match the column type: text for cards.front and citext for master_cards.front.
func dedupeByKey[T any](items []T, key func(T) string, diagnostic func(dropped, survivor T) CardImportError) ([]T, []CardImportError) {
	lastIndex := make(map[string]int, len(items))
	for i, item := range items {
		lastIndex[key(item)] = i
	}
	kept := make([]T, 0, len(items))
	var dropErrors []CardImportError
	for i, item := range items {
		if survivor := lastIndex[key(item)]; survivor != i {
			dropErrors = append(dropErrors, diagnostic(item, items[survivor]))
			continue
		}
		kept = append(kept, item)
	}
	return kept, dropErrors
}
