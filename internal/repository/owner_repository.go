package repository

import (
	"context"
	"fmt"
	"voca-wallet/internal/entity"

	"gorm.io/gorm"
)

type OwnerRepository interface {
	Create(ctx context.Context, owner *entity.Owner) error
	WithTransaction(trx *gorm.DB) OwnerRepository
}

type ownerRepository struct {
	db *gorm.DB
}

func NewOwnerRepository(db *gorm.DB) OwnerRepository {
	return &ownerRepository{db}
}

func (o *ownerRepository) Create(ctx context.Context, owner *entity.Owner) error {
	if err := o.db.WithContext(ctx).Create(owner).Error; err != nil {
		return fmt.Errorf("failed to create new owner, error: %w", err)
	}
	return nil
}

func (o *ownerRepository) WithTransaction(trx *gorm.DB) OwnerRepository {
	return &ownerRepository{trx}
}
