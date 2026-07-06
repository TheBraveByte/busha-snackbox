package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/exchange/service"
	"github.com/iamyak/snackbox/internal/exchange/types"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) HandleRate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		rate, err := h.svc.Rate(r.Context(), q.Get("base"), q.Get("counter"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, rate)
	}
}

func (h *Handler) HandlePreview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in types.PreviewRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		preview, err := h.svc.Preview(r.Context(), in)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, preview)
	}
}

func (h *Handler) HandleExecute() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in types.ExecuteRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		res, err := h.svc.Execute(r.Context(), in)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, res)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	var ae *busha.APIError
	if errors.As(err, &ae) {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": ae.Message})
		return
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}
