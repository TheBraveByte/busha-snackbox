package webhooks

import (
	"github.com/iamyak/snackbox/internal/store"
	"github.com/iamyak/snackbox/internal/webhooks/service"
)

func NewService(db *store.Store, webhookSecret string) *service.Service {
	return service.NewService(db, webhookSecret)
}