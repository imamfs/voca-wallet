package dto

import "github.com/shopspring/decimal"

type CreateWalletRequest struct {
	OwnerID  string `json:"owner_id" binding:"required"`
	Currency string `json:"currency" binding:"required,len=3"`
}

type TopUpWalletRequest struct {
	TransactionID string          `json:"transaction_id" binding:"required"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
}

type PaymentWalletRequest struct {
	TransactionID string          `json:"transaction_id" binding:"required"`
	Description   string          `json:"description" binding:"required,max=25"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
}

type TransferWalletRequest struct {
	FromWalletID  string          `json:"from_wallet_id" binding:"required"`
	ToWalletID    string          `json:"to_wallet_id" binding:"required"`
	TransactionID string          `json:"transaction_id" binding:"required"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
	Description   string          `json:"description" binding:"required"`
}

type SuspendWalletRequest struct {
	Currency string `json:"currency" binding:"required,len=3"`
}
