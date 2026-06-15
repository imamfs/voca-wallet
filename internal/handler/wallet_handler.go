package handler

import (
	"fmt"
	"net/http"
	"voca-wallet/internal/dto"
	"voca-wallet/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type walletHandler struct {
	walletService service.WalletService
}

func NewWalletHandler(walletService service.WalletService) *walletHandler {
	return &walletHandler{walletService}
}

func (h *walletHandler) CreateHandler(ctx *gin.Context) {
	var newWallet dto.CreateWalletRequest

	if err := ctx.ShouldBindJSON(&newWallet); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.CreateWalletData]{
			Status:  false,
			Message: "invalid request",
			Data:    dto.CreateWalletData{},
		})
		return
	}

	httpStatus, message, data := h.walletService.NewWallet(ctx.Request.Context(), newWallet)

	ctx.JSON(httpStatus, dto.WalletResponse[dto.CreateWalletData]{
		Status:  setStatus(httpStatus),
		Message: message,
		Data:    data,
	})
}

func (h *walletHandler) TopUpHandler(ctx *gin.Context) {
	walletId := ctx.Param("id")
	var topUp dto.TopUpWalletRequest

	if err := ctx.ShouldBindJSON(&topUp); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.TopUpWalletData]{
			Status:  false,
			Message: "invalid request",
			Data:    dto.TopUpWalletData{},
		})
		return
	}

	if err := validateAmount(topUp.Amount); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.TopUpWalletData]{
			Status:  false,
			Message: err.Error(),
			Data:    dto.TopUpWalletData{},
		})
		return
	}

	httpStatus, message, data := h.walletService.TopUp(ctx.Request.Context(), topUp, walletId)

	ctx.JSON(httpStatus, dto.WalletResponse[dto.TopUpWalletData]{
		Status:  setStatus(httpStatus),
		Message: message,
		Data:    data,
	})
}

func (h *walletHandler) PaymentHandler(ctx *gin.Context) {
	walletId := ctx.Param("id")
	var payment dto.PaymentWalletRequest

	if err := ctx.ShouldBindJSON(&payment); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.PaymentWalletData]{
			Status:  false,
			Message: "invalid request",
			Data:    dto.PaymentWalletData{},
		})
		return
	}

	if err := validateAmount(payment.Amount); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.PaymentWalletData]{
			Status:  false,
			Message: err.Error(),
			Data:    dto.PaymentWalletData{},
		})
		return
	}

	httpStatus, message, data := h.walletService.PaymentWallet(ctx.Request.Context(), payment, walletId)

	ctx.JSON(httpStatus, dto.WalletResponse[dto.PaymentWalletData]{
		Status:  setStatus(httpStatus),
		Message: message,
		Data:    data,
	})
}

func (h *walletHandler) TransferHandler(ctx *gin.Context) {
	var transfer dto.TransferWalletRequest

	if err := ctx.ShouldBindJSON(&transfer); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.TransferWalletData]{
			Status:  false,
			Message: "invalid request",
			Data:    dto.TransferWalletData{},
		})
		return
	}

	if err := validateAmount(transfer.Amount); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.TransferWalletData]{
			Status:  false,
			Message: err.Error(),
			Data:    dto.TransferWalletData{},
		})
		return
	}

	httpStatus, message, data := h.walletService.TransferWallet(ctx.Request.Context(), transfer)

	ctx.JSON(httpStatus, dto.WalletResponse[dto.TransferWalletData]{
		Status:  setStatus(httpStatus),
		Message: message,
		Data:    data,
	})
}

func (h *walletHandler) SuspendHandler(ctx *gin.Context) {
	walletId := ctx.Param("id")

	if walletId == "" {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.SuspendWalletData]{
			Status:  false,
			Message: "invalid request",
			Data:    dto.SuspendWalletData{},
		})
		return
	}

	httpStatus, message, data := h.walletService.SuspendWallet(ctx.Request.Context(), walletId)

	ctx.JSON(httpStatus, dto.WalletResponse[dto.SuspendWalletData]{
		Status:  setStatus(httpStatus),
		Message: message,
		Data:    data,
	})
}

func (h *walletHandler) InfoHandler(ctx *gin.Context) {
	walletId := ctx.Param("id")

	if walletId == "" {
		ctx.JSON(http.StatusBadRequest, dto.WalletResponse[dto.WalletStatusData]{
			Status:  false,
			Message: "invalid request",
			Data:    dto.WalletStatusData{},
		})
		return
	}

	httpStatus, message, data := h.walletService.InfoWallet(ctx.Request.Context(), walletId)

	ctx.JSON(httpStatus, dto.WalletResponse[dto.WalletStatusData]{
		Status:  setStatus(httpStatus),
		Message: message,
		Data:    data,
	})
}

func setStatus(httpCode int) bool {
	var status bool
	if httpCode == http.StatusOK || httpCode == http.StatusCreated {
		status = true
	} else {
		status = false
	}
	return status
}

func validateAmount(amount decimal.Decimal) error {
	if amount.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("amount cannot be less than zero")
	}
	return nil
}
