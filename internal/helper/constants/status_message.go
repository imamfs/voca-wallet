package constants

const (
	StatusSuccess             = "successful"
	StatusWalletNotFound      = "wallet not found"
	StatusDuplicateTrxId      = "duplicate transaction_id"
	StatusDuplicateCurrency   = "duplicate currency"
	StatusWalletSuspended     = "wallet suspended"
	StatusInvalidCurrency     = "invalid destination currency"
	StatusInsufficientBalance = "insufficient balance"
	StatusInternalError       = "internal server error"

	WalletStatusActive    = "ACTIVE"
	WalletStatusSuspended = "SUSPENDED"

	TrxTopUp       = "TOPUP"
	TrxPayment     = "PAYMENT"
	TrxTransferIn  = "TRANSFER-IN"
	TrxTransferOut = "TRANSFER-OUT"
)
