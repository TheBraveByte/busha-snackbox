package subaccounts

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/subaccounts/handler"
	"github.com/iamyak/snackbox/internal/subaccounts/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/subaccounts", func(r chi.Router) {
		r.Get("/", h.HandleList())
		r.Get("/{id}/balances", h.HandleBalances())
	})
}
