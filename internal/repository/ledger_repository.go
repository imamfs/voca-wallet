package repository

import (
	"context"
	"fmt"
	"voca-wallet/internal/entity"

	"gorm.io/gorm"
)

type LedgerRepository interface {
	Create(ctx context.Context, ledger *entity.Ledger) error
	FindByTrxID(ctx context.Context, trxId string) (bool, error)
	WithTransaction(tx *gorm.DB) LedgerRepository
}

type ledgerRepository struct {
	db *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) LedgerRepository {
	return &ledgerRepository{db}
}

func (l *ledgerRepository) Create(ctx context.Context, ledger *entity.Ledger) error {
	if err := l.db.WithContext(ctx).Create(ledger).Error; err != nil {
		return fmt.Errorf("failed to create new ledger, error: %w", err)
	}
	return nil
}

func (l *ledgerRepository) FindByTrxID(ctx context.Context, trxId string) (bool, error) {
	result := l.db.WithContext(ctx).Where("transaction_id = ?", trxId).Find(&entity.Ledger{})

	if result.Error != nil {
		return false, fmt.Errorf("failed to find wallet ledger, error: %v", result.Error.Error())
	}

	return result.RowsAffected > 0, nil
}

func (l *ledgerRepository) WithTransaction(tx *gorm.DB) LedgerRepository {
	return &ledgerRepository{tx}
}
