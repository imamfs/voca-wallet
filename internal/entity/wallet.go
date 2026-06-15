package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

type Wallet struct {
	ID        string          `gorm:"column:id;primaryKey;type:varchar(20)"`
	OwnerID   string          `gorm:"column:owner_id;uniqueIndex:wallet_owner_id_currency_key;not null"`
	Currency  string          `gorm:"column:currency;uniqueIndex:wallet_owner_id_currency_key;not null"`
	Balance   decimal.Decimal `gorm:"column:balance;type:decimal(20,2);not null;default:0"`
	Status    string          `gorm:"column:status;not null"` // ACTIVE, SUSPENDED
	CreatedAt time.Time       `gorm:"column:created_at"`
	UpdatedAt time.Time       `gorm:"column:updated_at"`
}
