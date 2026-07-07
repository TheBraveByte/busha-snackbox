package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	adminInit "github.com/iamyak/snackbox/internal/admin"
	"github.com/iamyak/snackbox/internal/busha"
	catalogInit "github.com/iamyak/snackbox/internal/catalog"
	customerInit "github.com/iamyak/snackbox/internal/customer"
	exchangeInit "github.com/iamyak/snackbox/internal/exchange"
	ordersInit "github.com/iamyak/snackbox/internal/orders"
	ordersRepo "github.com/iamyak/snackbox/internal/orders/repository"
	plInit "github.com/iamyak/snackbox/internal/paymentlinks"
	payoutsInit "github.com/iamyak/snackbox/internal/payouts"
	"github.com/iamyak/snackbox/internal/server"
	"github.com/iamyak/snackbox/internal/store"
	subaccountsInit "github.com/iamyak/snackbox/internal/subaccounts"
	transactionsInit "github.com/iamyak/snackbox/internal/transactions"
	walletInit "github.com/iamyak/snackbox/internal/wallet"
	webhooksInit "github.com/iamyak/snackbox/internal/webhooks"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	_ = godotenv.Load(".env")
	_ = godotenv.Load("../../.env")

	port := envOr("PORT", "8080")
	baseURL := envOr("BUSHA_BASE_URL", "https://api.sandbox.busha.so")
	secret := os.Getenv("BUSHA_SECRET_KEY")
	public := os.Getenv("BUSHA_PUBLIC_KEY")
	if secret == "" || public == "" {
		logger.Warn("BUSHA_SECRET_KEY or BUSHA_PUBLIC_KEY not set; Busha calls will fail")
	}

	db, err := store.New("db.json")
	if err != nil {
		logger.Error("failed to initialize store", "err", err)
		os.Exit(1)
	}

	bushaClient := busha.NewClient(busha.ClientOptions{
		BaseURL:   baseURL,
		SecretKey: secret,
		PublicKey: public,
		Logger:    logger,
	})

	webhookSecret := os.Getenv("BUSHA_WEBHOOK_SECRET")

	checkoutBaseURL := "https://staging.pay.busha.co"
	if baseURL == "https://api.busha.io" {
		checkoutBaseURL = "https://pay.busha.co"
	}

	catalogSvc := catalogInit.NewService()
	orderRepo := ordersRepo.NewRepository(db)
	orderSvc := ordersInit.NewService(orderRepo, bushaClient, catalogSvc, db)
	orderSvc.SetCheckoutBaseURL(checkoutBaseURL)
	walletSvc := walletInit.NewService(bushaClient)
	payoutsSvc := payoutsInit.NewService(bushaClient)
	paymentLinksSvc := plInit.NewService(bushaClient)
	adminSvc := adminInit.NewService(db, bushaClient)
	webhookSvc := webhooksInit.NewService(db, webhookSecret)
	transactionsSvc := transactionsInit.NewService(bushaClient)
	exchangeSvc := exchangeInit.NewService(bushaClient)
	subaccountsSvc := subaccountsInit.NewService(bushaClient)
	customerSvc := customerInit.NewService(bushaClient)

	srv := server.NewServer(":"+port, catalogSvc, orderSvc, walletSvc, payoutsSvc, paymentLinksSvc, adminSvc, webhookSvc, transactionsSvc, exchangeSvc, subaccountsSvc, customerSvc)

	go func() {
		logger.Info("snackbox listening", "addr", ":"+port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
