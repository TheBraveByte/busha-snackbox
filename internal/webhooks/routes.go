package webhooks

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/webhooks/handler"
	"github.com/iamyak/snackbox/internal/webhooks/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/webhooks", func(r chi.Router) {
		r.Post("/busha", h.HandleBusha())
	})
}