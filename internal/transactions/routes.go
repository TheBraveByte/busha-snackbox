package transactions

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/transactions/handler"
	"github.com/iamyak/snackbox/internal/transactions/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/transactions", func(r chi.Router) {
		r.Get("/", h.HandleList())
	})
}
