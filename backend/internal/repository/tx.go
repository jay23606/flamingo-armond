package repository

import (
	"context"

	"gorm.io/gorm"
)

type Tx interface{ conn() *gorm.DB }

type gormTx struct{ db *gorm.DB }

func (tx gormTx) conn() *gorm.DB { return tx.db }

type TxRunner func(ctx context.Context, fn func(tx Tx) error) error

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
