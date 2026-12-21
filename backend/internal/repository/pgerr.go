package repository

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func pgConstraintViolation(err error, code, constraintSubstr string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code && strings.Contains(pgErr.ConstraintName, constraintSubstr)
}

func pgInvalidTextRepresentation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}

func isCanonicalUUID(id string) bool {
	// uuid.Validate also accepts braced, hyphenless and urn:uuid: forms.
	return len(id) == 36 && uuid.Validate(id) == nil
}

// The schema names text length checks <table>_<column>_length.
const textLengthConstraintSuffix = "_length"

// A single grapheme can contain unbounded combining marks, and poorly compressible
// text can exceed the index byte limit. Both are input problems users can fix.
type TextLengthViolationError struct {
	Constraint string
	Field      string
}

func (e *TextLengthViolationError) Error() string {
	return "repository: text length constraint violated: " + e.Constraint
}

func classifyTextLengthViolation(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		return nil
	}
	field, ok := textLengthConstraintField(pgErr.ConstraintName)
	if !ok {
		return nil
	}
	return &TextLengthViolationError{Constraint: pgErr.ConstraintName, Field: field}
}

func textLengthConstraintField(name string) (string, bool) {
	stem, ok := strings.CutSuffix(name, textLengthConstraintSuffix)
	if !ok {
		return "", false
	}
	i := strings.LastIndex(stem, "_")
	if i < 0 || i == len(stem)-1 {
		return "", false
	}
	return stem[i+1:], true
}

// PostgreSQL versions use either index_form_tuple or index_form_tuple_context.
const indexFormTupleRoutine = "index_form_tuple"

// The tuple check omits the index name. Only front has variable length among
// the indexed columns on cards and master_cards.
func classifyFrontIndexRowTooLarge(err error, frontIndex string) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "54000" {
		return nil
	}
	// lc_messages can translate the error message.
	named := pgErr.ConstraintName == frontIndex
	indexTuple := pgErr.ConstraintName == "" && strings.HasPrefix(pgErr.Routine, indexFormTupleRoutine)
	if !named && !indexTuple {
		return nil
	}
	return &TextLengthViolationError{Constraint: frontIndex, Field: "front"}
}
