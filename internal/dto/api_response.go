package dto

import "github.com/shopspring/decimal"

type WalletResponse[T any] struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type CreateWalletData struct {
	WalletID  string `json:"wallet_id"`
	OwnerID   string `json:"owner_id"`
	Currency  string `json:"currency"`
	CreatedAt string `json:"created_at"`
}

type TopUpWalletData struct {
	WalletID      string          `json:"wallet_id"`
	TransactionID string          `json:"transaction_id"`
	Balance       decimal.Decimal `json:"balance"`
}

type PaymentWalletData struct {
	WalletID      string          `json:"wallet_id"`
	TransactionID string          `json:"transaction_id"`
	Amount        decimal.Decimal `json:"amount"`
	LatestBalance decimal.Decimal `json:"latest_balance"`
}

type TransferWalletData struct {
	FromWalletID  string          `json:"from_wallet_id"`
	ToWalletID    string          `json:"to_wallet_id"`
	TransactionID string          `json:"transaction_id"`
	LatestBalance decimal.Decimal `json:"latest_balance"`
}

type SuspendWalletData struct {
	WalletID    string `json:"wallet_id"`
	SuspendedAt string `json:"suspended_at"`
}

type WalletStatusData struct {
	WalletID string          `json:"wallet_id"`
	Currency string          `json:"currency"`
	Status   string          `json:"status"` // ACTIVE, SUSPENDED
	Balance  decimal.Decimal `json:"balance"`
}
