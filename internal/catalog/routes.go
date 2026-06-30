package catalog

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/catalog/handler"
	"github.com/iamyak/snackbox/internal/catalog/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/catalog", func(r chi.Router) {
		r.Get("/", h.HandleList())
		r.Get("/{id}", h.HandleGet())
	})
}
