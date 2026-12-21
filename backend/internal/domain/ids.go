package domain

import (
	"github.com/google/uuid"
	"github.com/rotisserie/eris"
)

var newV7 = uuid.NewV7

// Propagate UUID generation errors as required by .claude/rules/go-library-gotchas.md.
func NewID() (string, error) {
	id, err := newV7()
	if err != nil {
		return "", eris.Wrap(err, "domain: new uuid v7")
	}
	return id.String(), nil
}
