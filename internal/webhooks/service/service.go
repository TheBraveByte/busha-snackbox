package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/orders/types"
	"github.com/iamyak/snackbox/internal/store"
)

type Service struct {
	db            *store.Store
	webhookSecret string
}

func NewService(db *store.Store, webhookSecret string) *Service {
	return &Service{db: db, webhookSecret: webhookSecret}
}

func (s *Service) VerifySignature(body []byte, signature string) bool {
	if s.webhookSecret == "" {
		slog.Warn("webhook: no secret configured, skipping verification")
		return true
	}
	// Busha signs the raw body with HMAC-SHA256 and sends the digest base64-encoded
	// in the x-bu-signature header (see docs.busha.io/guides/webhooks/setup).
	mac := hmac.New(sha256.New, []byte(s.webhookSecret))
	mac.Write(body)
	expected := mac.Sum(nil)
	actual, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		slog.Warn("webhook: signature is not valid base64", "err", err)
		return false
	}
	return hmac.Equal(actual, expected)
}

type paymentRequestEvent struct {
	ID     string                      `json:"id"`
	Status busha.PaymentRequestStatus  `json:"status"`
}

type transferEvent struct {
	ID     string              `json:"id"`
	Status busha.TransferStatus `json:"status"`
}

func (s *Service) ProcessEvent(event string, data json.RawMessage) error {
	switch event {
	case "payment_request.paid", "payment_request.failed", "payment_request.expired",
		"payment_request.completed", "payment_request.cancelled":
		var ev paymentRequestEvent
		if err := json.Unmarshal(data, &ev); err != nil {
			return fmt.Errorf("unmarshal payment_request event: %w", err)
		}
		return s.handlePaymentRequestEvent(ev)

	case "transfer.completed", "transfer.failed":
		var ev transferEvent
		if err := json.Unmarshal(data, &ev); err != nil {
			return fmt.Errorf("unmarshal transfer event: %w", err)
		}
		slog.Info("webhook: transfer event", "id", ev.ID, "status", ev.Status)
		return nil

	default:
		slog.Info("webhook: unhandled event", "event", event)
		return nil
	}
}

func (s *Service) handlePaymentRequestEvent(ev paymentRequestEvent) error {
	order, err := s.db.GetOrderByPaymentRequestID(ev.ID)
	if err != nil {
		return fmt.Errorf("order lookup by payment_request_id %s: %w", ev.ID, err)
	}

	oldStatus := order.Status
	applyBushaStatus(order, ev.Status)
	if order.Status == oldStatus {
		return nil
	}

	if err := s.db.SaveOrder(order); err != nil {
		return fmt.Errorf("save order %s: %w", order.ID, err)
	}
	slog.Info("webhook: order updated", "order_id", order.ID, "old", oldStatus, "new", order.Status)
	return nil
}

func applyBushaStatus(o *store.Order, bushaStatus busha.PaymentRequestStatus) {
	switch bushaStatus {
	case busha.PaymentRequestStatusPaid,
		busha.PaymentRequestStatusCompleted,
		busha.PaymentRequestStatusSuccess,
		busha.PaymentRequestStatusSuccessful:
		o.Status = types.StatusPaid
	case busha.PaymentRequestStatusFailed,
		busha.PaymentRequestStatusCancelled,
		busha.PaymentRequestStatusCanceled:
		o.Status = types.StatusFailed
	case busha.PaymentRequestStatusExpired:
		o.Status = types.StatusExpired
	}
}