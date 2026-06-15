package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

type Ledger struct {
	ID              int64           `gorm:"column:id;primaryKey"`
	WalletID        string          `gorm:"column:wallet_id;not null"`
	TransactionID   string          `gorm:"column:transaction_id;not null"`
	TransactionType string          `gorm:"column:transaction_type;not null"` // TOP UP, PAYMENT, TRANSFER IN OR OUT
	Currency        string          `gorm:"column:currency"`
	Description     string          `gorm:"column:description"`
	Amount          decimal.Decimal `gorm:"column:amount;not null;type:decimal(20,2)"`
	Balance         decimal.Decimal `gorm:"column:balance;not null;type:decimal(20,2)"`
	CreatedAt       time.Time       `gorm:"column:created_at;not null"`
}
