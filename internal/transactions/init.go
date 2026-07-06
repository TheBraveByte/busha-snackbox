package transactions

import (
	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/transactions/service"
)

func NewService(b *busha.Client) *service.Service { return service.NewService(b) }
