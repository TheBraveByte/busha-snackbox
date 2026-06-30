package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/orders/service"
	"github.com/iamyak/snackbox/internal/store"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

type createReq struct {
	Items         []service.CartLine `json:"items"`
	CustomerEmail string             `json:"customer_email"`
}

type createResp struct {
	OrderID     string            `json:"order_id"`
	CheckoutURL string            `json:"checkout_url,omitempty"`
	PaymentBank *store.PaymentBank `json:"payment_bank,omitempty"`
}

func (h *Handler) HandleList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email := r.URL.Query().Get("email")
		var orders []store.Order
		if email != "" {
			orders = h.svc.ListByEmail(email)
		} else {
			orders = h.svc.List()
		}
		if orders == nil {
			orders = []store.Order{}
		}
		writeJSON(w, http.StatusOK, orders)
	}
}

func (h *Handler) HandleCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		o, err := h.svc.Create(r.Context(), req.Items, req.CustomerEmail)
		if err != nil {
			var apiErr *busha.APIError
			if errors.As(err, &apiErr) {
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": apiErr.Message})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, createResp{OrderID: o.ID, CheckoutURL: o.CheckoutURL, PaymentBank: o.PaymentBank})
	}
}

func (h *Handler) HandleGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		o, err := h.svc.Get(r.Context(), id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, o)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
