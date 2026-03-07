package repository

import (
	"context"

	"gorm.io/gorm"
)

type (
	GormTransactionerMethod interface {
		Begin(ctx context.Context) *gorm.DB
		Commit(tx *gorm.DB) error
		Rollback(tx *gorm.DB)
	}

	gormTransactioner struct {
		db *gorm.DB
	}
)

// NewGormTransactioner
func ModuleGormTransactioner(db *gorm.DB) GormTransactionerMethod {
	return &gormTransactioner{db: db}
}

// Begin
func (t *gormTransactioner) Begin(ctx context.Context) *gorm.DB {
	return t.db.WithContext(ctx).Begin()
}

// Commit
func (t *gormTransactioner) Commit(tx *gorm.DB) error {
	return tx.Commit().Error
}

// Rollback
func (t *gormTransactioner) Rollback(tx *gorm.DB) {
	tx.Rollback()
}
