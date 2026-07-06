package exchange

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/exchange/handler"
	"github.com/iamyak/snackbox/internal/exchange/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/exchange", func(r chi.Router) {
		r.Get("/rate", h.HandleRate())
		r.Post("/quote", h.HandlePreview())
		r.Post("/execute", h.HandleExecute())
	})
}
