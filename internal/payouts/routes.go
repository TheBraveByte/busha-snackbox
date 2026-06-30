package payouts

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/payouts/handler"
	"github.com/iamyak/snackbox/internal/payouts/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/payouts", func(r chi.Router) {
		r.Get("/banks", h.HandleBanks())
		r.Post("/resolve", h.HandleResolve())
		r.Post("/recipients", h.HandleCreateRecipient())
		r.Post("/", h.HandlePayout())
		r.Get("/{transferId}", h.HandleGetTransfer())
	})
}
