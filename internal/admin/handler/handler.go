package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/admin/service"
	"github.com/iamyak/snackbox/internal/admin/types"
	"github.com/iamyak/snackbox/internal/store"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) HandleDashboard() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, h.svc.Dashboard())
	}
}

func (h *Handler) HandleListCustomers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, h.svc.ListCustomers())
	}
}

func (h *Handler) HandleGetCustomer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		c, err := h.svc.GetCustomer(id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, errMsg("customer not found"))
				return
			}
			writeJSON(w, http.StatusInternalServerError, errMsg(err.Error()))
			return
		}
		writeJSON(w, http.StatusOK, c)
	}
}

func (h *Handler) HandleCreateCustomer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in types.CreateCustomerRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, errMsg("invalid json"))
			return
		}
		c, err := h.svc.CreateCustomer(r.Context(), in)
		if err != nil {
			if errors.Is(err, store.ErrDuplicateEmail) {
				writeJSON(w, http.StatusConflict, errMsg("customer with this email already exists"))
				return
			}
			writeJSON(w, http.StatusBadRequest, errMsg(err.Error()))
			return
		}
		writeJSON(w, http.StatusCreated, c)
	}
}

func (h *Handler) HandleUpdateCustomer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var in types.UpdateCustomerRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, errMsg("invalid json"))
			return
		}
		c, err := h.svc.UpdateCustomer(id, in)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, errMsg("customer not found"))
				return
			}
			writeJSON(w, http.StatusInternalServerError, errMsg(err.Error()))
			return
		}
		writeJSON(w, http.StatusOK, c)
	}
}

func (h *Handler) HandleDeleteCustomer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if err := h.svc.DeleteCustomer(id); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, errMsg("customer not found"))
				return
			}
			writeJSON(w, http.StatusInternalServerError, errMsg(err.Error()))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handler) HandleCustomerOrders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		orders := h.svc.CustomerOrders(id)
		if orders == nil {
			orders = []store.Order{}
		}
		writeJSON(w, http.StatusOK, orders)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func errMsg(m string) map[string]string { return map[string]string{"error": m} }
