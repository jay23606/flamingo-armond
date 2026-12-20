package repository

import (
	"context"

	"gorm.io/gorm"
)

// Tx is the transaction handle repositories accept. It is a type ALIAS (not a
// defined type) so every existing *gorm.DB value, closure, and test fixture
// stays assignable with zero behavior change; the usecase layer names
// repository.Tx and stops importing gorm directly.
type Tx = *gorm.DB

// TxRunner runs fn inside one database transaction: a non-nil error rolls back.
type TxRunner func(ctx context.Context, fn func(tx Tx) error) error

// NewTxRunner returns the runner backed by db, or nil when db is nil.
func NewTxRunner(db *gorm.DB) TxRunner {
	if db == nil {
		return nil
	}
	return func(ctx context.Context, fn func(tx Tx) error) error {
		return db.WithContext(ctx).Transaction(fn)
	}
}
