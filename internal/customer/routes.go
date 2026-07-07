package customer

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/customer/handler"
	"github.com/iamyak/snackbox/internal/customer/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/me", func(r chi.Router) {
		r.Post("/session", h.HandleSignIn())
		r.Post("/signout", h.HandleSignOut())
		r.Get("/", h.HandleMe())
		r.Get("/wallet", h.HandleWallet())
		r.Get("/accounts", h.HandleAccounts())
		r.Get("/transactions", h.HandleTransactions())
		r.Get("/exchange/rate", h.HandleRate())
		r.Post("/exchange/quote", h.HandlePreview())
		r.Post("/exchange/convert", h.HandleConvert())
	})
}
