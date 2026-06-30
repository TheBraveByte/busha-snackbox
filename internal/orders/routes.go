package orders

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/orders/handler"
	"github.com/iamyak/snackbox/internal/orders/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service, idempotency func(http.Handler) http.Handler) {
	h := handler.NewHandler(svc)
	mux.Route("/api/orders", func(r chi.Router) {
		r.Get("/", h.HandleList())
		r.With(idempotency).Post("/", h.HandleCreate())
		r.Get("/{id}", h.HandleGet())
	})
}
