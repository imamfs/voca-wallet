package repository

import (
	"context"
	"errors"
	"fmt"
	"voca-wallet/internal/entity"
	"voca-wallet/internal/helper/failure"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WalletRepository interface {
	FindById(ctx context.Context, walletId string) (entity.Wallet, error)
	FindByIdLock(ctx context.Context, walletId string) (*entity.Wallet, error)
	FindByOwnerAndCurrency(ctx context.Context, ownerId string, currency string) (*entity.Wallet, error)
	FindExistingOwnerAndCurrency(ctx context.Context, ownerId string, currency string) (bool, error)
	Create(ctx context.Context, wallet *entity.Wallet) error
	UpdateBalance(ctx context.Context, wallet *entity.Wallet) error
	UpdateStatus(ctx context.Context, wallet *entity.Wallet) error
	WithTransaction(tx *gorm.DB) WalletRepository
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletRepository{db}
}

func (w *walletRepository) FindById(ctx context.Context, walletId string) (entity.Wallet, error) {
	var wallet entity.Wallet
	if err := w.db.WithContext(ctx).Where("id = ?", walletId).First(&wallet).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Wallet{}, failure.ErrWalletNotFound
		}
		return entity.Wallet{}, fmt.Errorf("fetch wallet failed, error: %w", err)
	}
	return wallet, nil
}

func (w *walletRepository) FindByIdLock(ctx context.Context, walletId string) (*entity.Wallet, error) {
	var wallet entity.Wallet
	if err := w.db.WithContext(ctx).Clauses(clause.Locking{
		Strength: "UPDATE", Table: clause.Table{Name: clause.CurrentTable},
	}).Where("id = ?", walletId).First(&wallet).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, failure.ErrWalletNotFound
		}
		return nil, fmt.Errorf("failed to find wallet, error: %w", err)
	}
	return &wallet, nil
}

func (w *walletRepository) FindByOwnerAndCurrency(ctx context.Context, ownerId string, currency string) (*entity.Wallet, error) {
	var wallet entity.Wallet
	if err := w.db.WithContext(ctx).Clauses(clause.Locking{
		Strength: "UPDATE", Table: clause.Table{Name: clause.CurrentTable},
	}).Where("owner_id = ? AND currency = ?", ownerId, currency).First(&wallet).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, failure.ErrWalletNotFound
		}
		return nil, fmt.Errorf("failed to find wallet, error: %w", err)
	}
	return &wallet, nil
}

func (w *walletRepository) FindExistingOwnerAndCurrency(ctx context.Context, ownerId string, currency string) (bool, error) {
	var wallet entity.Wallet
	result := w.db.WithContext(ctx).Where("owner_id = ? AND currency = ?", ownerId, currency).Find(&wallet)

	if result.Error != nil {
		return false, fmt.Errorf("failed to find existing owner id and currency, error: %w", result.Error)
	}

	return result.RowsAffected > 0, nil
}

func (w *walletRepository) Create(ctx context.Context, wallet *entity.Wallet) error {
	if err := w.db.WithContext(ctx).Create(wallet).Error; err != nil {
		return fmt.Errorf("failed to create new wallet, error: %w", err)
	}
	return nil
}

func (w *walletRepository) UpdateBalance(ctx context.Context, wallet *entity.Wallet) error {
	/*result := w.db.WithContext(ctx).Model(&entity.Wallet{}).
		Where("id = ?", wallet.ID).Updates(entity.Wallet{
		Balance: wallet.Balance, UpdatedAt: wallet.UpdatedAt,
	})*/

	result := w.db.WithContext(ctx).Model(&entity.Wallet{}).Where("id = ?", wallet.ID).
		Select("balance", "updated_at").Updates(map[string]interface{}{
		"balance": wallet.Balance, "updated_at": wallet.UpdatedAt,
	})

	if result.Error != nil {
		return fmt.Errorf("failed to update wallet, error: %w", result.Error)
	}

	return nil
}

func (w *walletRepository) UpdateStatus(ctx context.Context, wallet *entity.Wallet) error {
	/*result := w.db.WithContext(ctx).Model(&entity.Wallet{}).
		Where("id = ?", wallet.ID).Updates(entity.Wallet{
		Balance: wallet.Balance, UpdatedAt: wallet.UpdatedAt, Status: wallet.Status,
	})*/

	result := w.db.WithContext(ctx).Model(&entity.Wallet{}).Where("id = ?", wallet.ID).
		Select("status", "updated_at").Updates(map[string]interface{}{
		"status": wallet.Status, "updated_at": wallet.UpdatedAt,
	})

	if result.Error != nil {
		return fmt.Errorf("failed to update wallet, error: %w", result.Error)
	}

	return nil
}

func (w *walletRepository) WithTransaction(tx *gorm.DB) WalletRepository {
	return &walletRepository{tx}
}
