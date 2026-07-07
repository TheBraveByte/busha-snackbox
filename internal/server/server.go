package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"golang.org/x/time/rate"

	"github.com/iamyak/snackbox/internal/admin"
	adminSvc "github.com/iamyak/snackbox/internal/admin/service"
	"github.com/iamyak/snackbox/internal/catalog"
	catalogSvc "github.com/iamyak/snackbox/internal/catalog/service"
	"github.com/iamyak/snackbox/internal/customer"
	customerSvc "github.com/iamyak/snackbox/internal/customer/service"
	"github.com/iamyak/snackbox/internal/orders"
	ordersSvc "github.com/iamyak/snackbox/internal/orders/service"
	"github.com/iamyak/snackbox/internal/paymentlinks"
	plSvc "github.com/iamyak/snackbox/internal/paymentlinks/service"
	"github.com/iamyak/snackbox/internal/exchange"
	exchangeSvc "github.com/iamyak/snackbox/internal/exchange/service"
	"github.com/iamyak/snackbox/internal/payouts"
	payoutsSvc "github.com/iamyak/snackbox/internal/payouts/service"
	"github.com/iamyak/snackbox/internal/subaccounts"
	subaccountsSvc "github.com/iamyak/snackbox/internal/subaccounts/service"
	"github.com/iamyak/snackbox/internal/transactions"
	transactionsSvc "github.com/iamyak/snackbox/internal/transactions/service"
	"github.com/iamyak/snackbox/internal/wallet"
	walletSvc "github.com/iamyak/snackbox/internal/wallet/service"
	"github.com/iamyak/snackbox/internal/webhooks"
	webhooksSvc "github.com/iamyak/snackbox/internal/webhooks/service"
)

func NewServer(
	addr string,
	catalogS *catalogSvc.Service,
	ordersS *ordersSvc.Service,
	walletS *walletSvc.Service,
	payoutsS *payoutsSvc.Service,
	plS *plSvc.Service,
	adminS *adminSvc.Service,
	webhooksS *webhooksSvc.Service,
	txnsS *transactionsSvc.Service,
	exchangeS *exchangeSvc.Service,
	subaccountsS *subaccountsSvc.Service,
	customerS *customerSvc.Service,
) *http.Server {

	limiterStore := newRateLimiterStore(rate.Limit(10), 20)
	idemStore := newIdempotencyStore(24 * time.Hour)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(bodySizeLimitMiddleware(1 << 20))
	r.Use(rateLimitMiddleware(limiterStore))
	r.Use(requestLogger)
	r.Use(corsMiddleware)
	r.Use(middleware.Recoverer)

	registerDomains(r, catalogS, ordersS, walletS, payoutsS, plS, adminS, webhooksS, txnsS, exchangeS, subaccountsS, customerS, idemStore)
	registerPages(r, catalogS)

	return &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func registerDomains(
	r *chi.Mux,
	c *catalogSvc.Service,
	o *ordersSvc.Service,
	w *walletSvc.Service,
	p *payoutsSvc.Service,
	pl *plSvc.Service,
	a *adminSvc.Service,
	wh *webhooksSvc.Service,
	txns *transactionsSvc.Service,
	ex *exchangeSvc.Service,
	sub *subaccountsSvc.Service,
	cust *customerSvc.Service,
	idem *idempotencyStore,
) {

	catalog.RegisterRoutes(r, c)
	orders.RegisterRoutes(r, o, idempotencyMiddleware(idem))
	wallet.RegisterRoutes(r, w)
	payouts.RegisterRoutes(r, p)
	paymentlinks.RegisterRoutes(r, pl)
	admin.RegisterRoutes(r, a)
	webhooks.RegisterRoutes(r, wh)
	transactions.RegisterRoutes(r, txns)
	exchange.RegisterRoutes(r, ex)
	subaccounts.RegisterRoutes(r, sub)
	customer.RegisterRoutes(r, cust)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.Info("http", "method", r.Method, "path", r.URL.Path, "status", ww.Status(), "dur", time.Since(start).String())
	})
}
