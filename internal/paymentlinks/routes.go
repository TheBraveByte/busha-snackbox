package paymentlinks

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/paymentlinks/handler"
	"github.com/iamyak/snackbox/internal/paymentlinks/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/payment-links", func(r chi.Router) {
		r.Get("/", h.HandleList())
		r.Post("/", h.HandleCreate())
		r.Get("/{id}", h.HandleGet())
		r.Post("/{id}/activate", h.HandleActivate())
	})
}
