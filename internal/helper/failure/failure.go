package failure

import (
	"errors"
	"net/http"
	"voca-wallet/internal/helper/constants"
)

var (
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrDuplicateTrxId      = errors.New("duplicate transaction id")
	ErrWalletSuspended     = errors.New("wallet suspended")
	ErrInvalidCurrency     = errors.New("invalid destination currency")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInternalServerError = errors.New("internal server error")
)

func MapErrorReturn(err error) (int, string) {
	switch {
	case errors.Is(err, ErrInvalidCurrency):
		return http.StatusBadRequest, constants.StatusInvalidCurrency
	case errors.Is(err, ErrInsufficientBalance):
		return http.StatusForbidden, constants.StatusInsufficientBalance
	case errors.Is(err, ErrWalletSuspended):
		return http.StatusForbidden, constants.StatusWalletSuspended
	case errors.Is(err, ErrWalletNotFound):
		return http.StatusNotFound, constants.StatusWalletNotFound
	case errors.Is(err, ErrDuplicateTrxId):
		return http.StatusConflict, constants.StatusDuplicateTrxId
	default:
		return http.StatusInternalServerError, constants.StatusInternalError
	}
}
