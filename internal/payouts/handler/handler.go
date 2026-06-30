package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/payouts/service"
	"github.com/iamyak/snackbox/internal/payouts/types"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) HandleResolve() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in types.ResolveRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, errMsg("invalid json"))
			return
		}
		out, err := h.svc.Resolve(r.Context(), in)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func (h *Handler) HandleCreateRecipient() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in types.CreateRecipientRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, errMsg("invalid json"))
			return
		}
		out, err := h.svc.CreateRecipient(r.Context(), in)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, out)
	}
}

func (h *Handler) HandleBanks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		out, err := h.svc.Banks(r.Context())
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func (h *Handler) HandlePayout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in types.PayoutRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, errMsg("invalid json"))
			return
		}
		out, err := h.svc.Payout(r.Context(), in)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, out)
	}
}

func (h *Handler) HandleGetTransfer() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "transferId")
		t, err := h.svc.GetTransfer(r.Context(), id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, t)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func errMsg(m string) map[string]string { return map[string]string{"error": m} }

func writeErr(w http.ResponseWriter, err error) {
	var ae *busha.APIError
	if errors.As(err, &ae) {
		writeJSON(w, http.StatusBadGateway, errMsg(ae.Message))
		return
	}
	writeJSON(w, http.StatusBadRequest, errMsg(err.Error()))
}
