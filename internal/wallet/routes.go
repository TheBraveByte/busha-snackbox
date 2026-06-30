package wallet

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/wallet/handler"
	"github.com/iamyak/snackbox/internal/wallet/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/wallet", func(r chi.Router) {
		r.Get("/", h.HandleSnapshot())
		r.Post("/addresses/{currency}/regenerate", h.HandleRegenerate())
	})
}
