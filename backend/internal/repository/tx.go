package repository

import (
	"context"

	"gorm.io/gorm"
)

// Tx is an open transaction. Only this package can reach the connection behind it.
type Tx interface{ conn() *gorm.DB }

type gormTx struct{ db *gorm.DB }

func (tx gormTx) conn() *gorm.DB { return tx.db }

// TxRunner runs fn inside one database transaction: a non-nil error rolls back.
type TxRunner func(ctx context.Context, fn func(tx Tx) error) error

// NewTxRunner returns the runner backed by db, or nil when db is nil.
func NewTxRunner(db *gorm.DB) TxRunner {
	if db == nil {
		return nil
	}
	return func(ctx context.Context, fn func(tx Tx) error) error {
		return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return fn(gormTx{db: tx})
		})
	}
}
