package main

import (
	"net/http"
	"time"
	"voca-wallet/config"
	"voca-wallet/infrastructure/pgsql"
	"voca-wallet/internal/handler"
	"voca-wallet/internal/repository"
	"voca-wallet/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {

	env, err := config.LoadConfig(".env")
	if err != nil {
		panic(err)
	}

	pgcfg := pgsql.PostgresConfig{
		Host:            env["DB_HOST"],
		Port:            env["DB_PORT"],
		User:            env["DB_USER"],
		Password:        env["DB_PASSWORD"],
		Name:            env["DB_NAME"],
		SSLMode:         "disable",
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		MaxConnLifetime: time.Hour,
	}

	pgsql, err := pgsql.NewPostgresDb(pgcfg)
	if err != nil {
		panic(err)
	}

	walletRepo := repository.NewWalletRepository(pgsql.DB)
	ledgerRepo := repository.NewLedgerRepository(pgsql.DB)
	service := service.NewWalletService(pgsql.DB, walletRepo, ledgerRepo)
	handler := handler.NewWalletHandler(service)

	router := gin.Default()
	router.POST("/wallets", handler.CreateHandler)
	router.POST("/wallets/:id/topup", handler.TopUpHandler)
	router.POST("/wallets/:id/pay", handler.PaymentHandler)
	router.POST("/wallets/transfer", handler.TransferHandler)
	router.POST("/wallets/:id/suspend", handler.SuspendHandler)
	router.GET("/wallets/:id", handler.InfoHandler)

	server := &http.Server{
		Addr:    env["APP_PORT"],
		Handler: router,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(err)
	}
}
