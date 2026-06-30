package admin

import (
	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/admin/handler"
	"github.com/iamyak/snackbox/internal/admin/service"
)

func RegisterRoutes(mux *chi.Mux, svc *service.Service) {
	h := handler.NewHandler(svc)
	mux.Route("/api/admin", func(r chi.Router) {
		r.Get("/dashboard", h.HandleDashboard())
		r.Get("/customers", h.HandleListCustomers())
		r.Post("/customers", h.HandleCreateCustomer())
		r.Get("/customers/{id}", h.HandleGetCustomer())
		r.Put("/customers/{id}", h.HandleUpdateCustomer())
		r.Delete("/customers/{id}", h.HandleDeleteCustomer())
		r.Get("/customers/{id}/orders", h.HandleCustomerOrders())
	})
}
