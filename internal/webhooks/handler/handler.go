package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/iamyak/snackbox/internal/webhooks/service"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

type webhookPayload struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

func (h *Handler) HandleBusha() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			slog.Error("webhook: read body failed", "err", err)
			w.WriteHeader(http.StatusOK)
			return
		}

		signature := r.Header.Get("X-Busha-Signature")
		if !h.svc.VerifySignature(body, signature) {
			slog.Warn("webhook: invalid signature")
			w.WriteHeader(http.StatusOK)
			return
		}

		var payload webhookPayload
		if err := json.Unmarshal(body, &payload); err != nil {
			slog.Error("webhook: invalid json", "err", err)
			w.WriteHeader(http.StatusOK)
			return
		}

		if err := h.svc.ProcessEvent(payload.Event, payload.Data); err != nil {
			slog.Error("webhook: process failed", "event", payload.Event, "err", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}
}
