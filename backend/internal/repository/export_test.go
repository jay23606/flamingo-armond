package repository

import "gorm.io/gorm"

func NewTxForTest(db *gorm.DB) Tx { return gormTx{db: db} }

func ConnForTest(tx Tx) *gorm.DB { return tx.conn() }
