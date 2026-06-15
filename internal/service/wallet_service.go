package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"voca-wallet/internal/dto"
	"voca-wallet/internal/entity"
	"voca-wallet/internal/helper/constants"
	"voca-wallet/internal/helper/failure"
	"voca-wallet/internal/helper/timeformat"
	"voca-wallet/internal/repository"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type WalletService interface {
	NewWallet(ctx context.Context, create dto.CreateWalletRequest) (int, string, dto.CreateWalletData)
	TopUp(ctx context.Context, topUp dto.TopUpWalletRequest, walletId string) (int, string, dto.TopUpWalletData)
	PaymentWallet(ctx context.Context, payment dto.PaymentWalletRequest, walletId string) (int, string, dto.PaymentWalletData)
	TransferWallet(ctx context.Context, transfer dto.TransferWalletRequest) (int, string, dto.TransferWalletData)
	SuspendWallet(ctx context.Context, walletId string) (int, string, dto.SuspendWalletData)
	InfoWallet(ctx context.Context, walletId string) (int, string, dto.WalletStatusData)
}

type walletService struct {
	db         *gorm.DB
	walletRepo repository.WalletRepository
	ledgerRepo repository.LedgerRepository
}

func NewWalletService(db *gorm.DB, walletRepo repository.WalletRepository, ledgerRepo repository.LedgerRepository) WalletService {
	return &walletService{db, walletRepo, ledgerRepo}
}

func (ws *walletService) NewWallet(ctx context.Context, create dto.CreateWalletRequest) (int, string, dto.CreateWalletData) {

	exist, err := ws.walletRepo.FindExistingOwnerAndCurrency(ctx, create.OwnerID, create.Currency)
	if err != nil {
		fmt.Printf("%v\n", err)
		code, message := failure.MapErrorReturn(err)
		return code, message, dto.CreateWalletData{}
	}

	if exist {
		fmt.Printf("duplicate owner: %s and currency: %s\n", create.OwnerID, create.Currency)
		return http.StatusConflict, constants.StatusDuplicateCurrency, dto.CreateWalletData{}
	}

	// generate wallet id
	walletId := generateWalletId(create)

	newWallet := &entity.Wallet{
		ID:        walletId,
		OwnerID:   create.OwnerID,
		Currency:  create.Currency,
		Status:    constants.WalletStatusActive,
		Balance:   decimal.NewFromInt(0),
		CreatedAt: timeformat.TimeNowUTC(),
		UpdatedAt: timeformat.TimeNowUTC(),
	}

	// save new wallet
	if err := ws.walletRepo.Create(ctx, newWallet); err != nil {
		fmt.Printf("%v\n", err)
		code, message := failure.MapErrorReturn(err)
		return code, message, dto.CreateWalletData{}
	}

	return http.StatusCreated, constants.StatusSuccess, dto.CreateWalletData{
		WalletID:  walletId,
		OwnerID:   create.OwnerID,
		Currency:  create.Currency,
		CreatedAt: timeformat.TimeNowGMT7String(),
	}
}

func (ws *walletService) TopUp(ctx context.Context, topUp dto.TopUpWalletRequest, walletId string) (int, string, dto.TopUpWalletData) {
	var balance decimal.Decimal

	// use db transaction to ensure data consistency.
	// if one process failed, it will rollback all the process
	err := ws.db.Transaction(func(tx *gorm.DB) error {
		// redefine repo wallet and ledger, with argument from gorm trx,
		// so all the process will synchronize
		walletTx := ws.walletRepo.WithTransaction(tx)
		ledgerTx := ws.ledgerRepo.WithTransaction(tx)

		// idempotency validation
		idempotencyExist, err := ledgerTx.FindByTrxID(ctx, topUp.TransactionID)
		if err != nil {
			return err
		}

		if idempotencyExist {
			return failure.ErrDuplicateTrxId
		}

		// lock wallet using select for update
		wallet, err := walletTx.FindByIdLock(ctx, walletId)
		if err != nil {
			return err
		}

		// validate wallet status
		if wallet.Status != constants.WalletStatusActive {
			return failure.ErrWalletSuspended
		}

		// update new balance, update date
		wallet.Balance = wallet.Balance.Add(topUp.Amount)
		balance = wallet.Balance
		wallet.UpdatedAt = timeformat.TimeNowUTC()

		if err := walletTx.UpdateBalance(ctx, wallet); err != nil {
			return err
		}

		// define ledger and save
		ledger := &entity.Ledger{
			WalletID:        wallet.ID,
			TransactionID:   topUp.TransactionID,
			TransactionType: constants.TrxTopUp,
			Currency:        wallet.Currency,
			Description:     "Top up balance",
			Amount:          topUp.Amount,
			Balance:         wallet.Balance,
			CreatedAt:       timeformat.TimeNowUTC(),
		}

		if err := ledgerTx.Create(ctx, ledger); err != nil {
			return err
		}

		return nil
	})

	// if return error, map type of error and http status code and message
	if err != nil {
		fmt.Printf("%v\n", err)
		code, message := failure.MapErrorReturn(err)
		return code, message, dto.TopUpWalletData{}
	}

	return http.StatusOK, constants.StatusSuccess, dto.TopUpWalletData{
		WalletID:      walletId,
		TransactionID: topUp.TransactionID,
		Balance:       balance,
	}
}

func (ws *walletService) PaymentWallet(ctx context.Context, payment dto.PaymentWalletRequest, walletId string) (int, string, dto.PaymentWalletData) {
	var balance decimal.Decimal

	// use db transaction to ensure data consistency.
	// if one process failed, it will rollback all the process
	err := ws.db.Transaction(func(tx *gorm.DB) error {
		// redefine repo wallet and ledger, with argument from gorm trx,
		// so all the process will synchronize
		walletTx := ws.walletRepo.WithTransaction(tx)
		ledgerTx := ws.ledgerRepo.WithTransaction(tx)

		// idempotency validation
		idempotencyExist, err := ledgerTx.FindByTrxID(ctx, payment.TransactionID)
		if err != nil {
			return err
		}

		if idempotencyExist {
			return failure.ErrDuplicateTrxId
		}

		// lock wallet using select for update
		wallet, err := walletTx.FindByIdLock(ctx, walletId)
		if err != nil {
			return err
		}

		// validate sufficiency balance, to prevent balance become negative
		if wallet.Balance.LessThan(payment.Amount) {
			return failure.ErrInsufficientBalance
		}

		// validate wallet status
		if wallet.Status != constants.WalletStatusActive {
			return failure.ErrWalletSuspended
		}

		// update new balance, update date
		wallet.Balance = wallet.Balance.Sub(payment.Amount)
		balance = wallet.Balance
		wallet.UpdatedAt = timeformat.TimeNowUTC()

		if err := walletTx.UpdateBalance(ctx, wallet); err != nil {
			return err
		}

		// define ledger and save
		ledger := &entity.Ledger{
			WalletID:        wallet.ID,
			TransactionID:   payment.TransactionID,
			TransactionType: constants.TrxPayment,
			Currency:        wallet.Currency,
			Description:     payment.Description,
			Amount:          payment.Amount.Neg(),
			Balance:         wallet.Balance,
			CreatedAt:       timeformat.TimeNowUTC(),
		}

		if err := ledgerTx.Create(ctx, ledger); err != nil {
			return err
		}

		return nil
	})

	// if return error, map type of error and http status code and message
	if err != nil {
		fmt.Printf("%v\n", err)
		code, message := failure.MapErrorReturn(err)
		return code, message, dto.PaymentWalletData{}
	}

	return http.StatusOK, constants.StatusSuccess, dto.PaymentWalletData{
		WalletID:      walletId,
		TransactionID: payment.TransactionID,
		Amount:        payment.Amount,
		LatestBalance: balance,
	}
}

func (ws *walletService) TransferWallet(ctx context.Context, transfer dto.TransferWalletRequest) (int, string, dto.TransferWalletData) {
	var balance decimal.Decimal

	// use db transaction to ensure data consistency.
	// if one process failed, it will rollback all the process
	err := ws.db.Transaction(func(tx *gorm.DB) error {
		// redefine repo wallet and ledger, with argument from gorm trx,
		// so all the process will synchronize
		walletTx := ws.walletRepo.WithTransaction(tx)
		ledgerTx := ws.ledgerRepo.WithTransaction(tx)

		// idempotency validation
		idempotencyExist, err := ledgerTx.FindByTrxID(ctx, transfer.TransactionID)
		if err != nil {
			return err
		}

		if idempotencyExist {
			return failure.ErrDuplicateTrxId
		}

		// lock source wallet using select for update
		sourceWallet, err := walletTx.FindByIdLock(ctx, transfer.FromWalletID)
		if err != nil {
			return err
		}

		// lock destination wallet using select for update
		destinationWallet, err := walletTx.FindByIdLock(ctx, transfer.ToWalletID)
		if err != nil {
			return err
		}

		// validate currency, only proceed same currency
		if sourceWallet.Currency != destinationWallet.Currency {
			return failure.ErrInvalidCurrency
		}

		// validate source wallet status
		if sourceWallet.Status != constants.WalletStatusActive {
			return failure.ErrWalletSuspended
		}

		// validate destination wallet status
		if destinationWallet.Status != constants.WalletStatusActive {
			return failure.ErrWalletSuspended
		}

		// validate sufficiency balance from source wallet
		if sourceWallet.Balance.LessThan(transfer.Amount) {
			return failure.ErrInsufficientBalance
		}

		// update new balance source balance, update date
		sourceWallet.Balance = sourceWallet.Balance.Sub(transfer.Amount)
		balance = sourceWallet.Balance

		// update new balance destination balance, update date
		destinationWallet.Balance = destinationWallet.Balance.Add(transfer.Amount)

		sourceWallet.UpdatedAt = sourceWallet.UpdatedAt.UTC()
		destinationWallet.UpdatedAt = destinationWallet.UpdatedAt.UTC()

		if err := walletTx.UpdateBalance(ctx, sourceWallet); err != nil {
			return err
		}

		if err := walletTx.UpdateBalance(ctx, destinationWallet); err != nil {
			return err
		}

		// define source and destionation ledger and save
		sourceLedger := &entity.Ledger{
			WalletID:        sourceWallet.ID,
			TransactionID:   transfer.TransactionID + "-OUT",
			TransactionType: constants.TrxTransferOut,
			Currency:        sourceWallet.Currency,
			Description:     transfer.Description,
			Amount:          transfer.Amount.Neg(),
			Balance:         sourceWallet.Balance,
			CreatedAt:       timeformat.TimeNowUTC(),
		}

		destinationLedger := &entity.Ledger{
			WalletID:        destinationWallet.ID,
			TransactionID:   transfer.TransactionID + "-IN",
			TransactionType: constants.TrxTransferIn,
			Currency:        destinationWallet.Currency,
			Description:     transfer.Description,
			Amount:          transfer.Amount,
			Balance:         destinationWallet.Balance,
			CreatedAt:       timeformat.TimeNowUTC(),
		}

		if err := ledgerTx.Create(ctx, sourceLedger); err != nil {
			return err
		}

		if err := ledgerTx.Create(ctx, destinationLedger); err != nil {
			return err
		}

		return nil
	})

	// if return error, map type of error and http status code and message
	if err != nil {
		fmt.Printf("%v\n", err)
		code, message := failure.MapErrorReturn(err)
		return code, message, dto.TransferWalletData{}
	}

	return http.StatusOK, constants.StatusSuccess, dto.TransferWalletData{
		FromWalletID:  transfer.FromWalletID,
		ToWalletID:    transfer.ToWalletID,
		TransactionID: transfer.TransactionID,
		LatestBalance: balance,
	}
}

func (ws *walletService) SuspendWallet(ctx context.Context, walletId string) (int, string, dto.SuspendWalletData) {
	var id string
	var suspendTime time.Time

	// use db transaction to ensure data consistency.
	// if one process failed, it will rollback all the process
	err := ws.db.Transaction(func(tx *gorm.DB) error {
		walletTx := ws.walletRepo.WithTransaction(tx)

		// lock wallet using select for update
		wallet, err := walletTx.FindByIdLock(ctx, walletId)
		if err != nil {
			return err
		}

		// update wallet status
		id = wallet.ID
		wallet.Status = constants.WalletStatusSuspended
		wallet.UpdatedAt = timeformat.TimeNowUTC()
		suspendTime = wallet.UpdatedAt

		return walletTx.UpdateStatus(ctx, wallet)
	})

	// if return error, map type of error and http status code and message
	if err != nil {
		fmt.Printf("%v\n", err)
		code, message := failure.MapErrorReturn(err)
		return code, message, dto.SuspendWalletData{}
	}

	return http.StatusOK, constants.StatusSuccess, dto.SuspendWalletData{
		WalletID:    id,
		SuspendedAt: timeformat.FormatTimeGMT7(suspendTime),
	}
}

func (ws *walletService) InfoWallet(ctx context.Context, walletId string) (int, string, dto.WalletStatusData) {
	// fetch wallet info from db
	wallet, err := ws.walletRepo.FindById(ctx, walletId)
	if err != nil {
		if errors.Is(err, failure.ErrWalletNotFound) {
			fmt.Printf("wallet not found for id: %s", walletId)
			code, message := failure.MapErrorReturn(err)
			return code, message, dto.WalletStatusData{}
		}
		fmt.Printf("%v\n", err)
		code, message := failure.MapErrorReturn(err)
		return code, message, dto.WalletStatusData{}
	}

	return http.StatusOK, constants.StatusSuccess, dto.WalletStatusData{
		WalletID: wallet.ID,
		Currency: wallet.Currency,
		Status:   wallet.Status,
		Balance:  wallet.Balance,
	}
}

func generateWalletId(data dto.CreateWalletRequest) string {
	currency := data.Currency
	dateJoin := timeformat.TimeNowGMT7().Format("20060102150405.000")
	finalJoinFormat := strings.Replace(dateJoin, ".", "", 1)
	return "WAL" + "-" + currency + "-" + finalJoinFormat
}
