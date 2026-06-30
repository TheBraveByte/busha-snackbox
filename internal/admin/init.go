package admin

import (
	"github.com/iamyak/snackbox/internal/admin/service"
	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/store"
)

func NewService(s *store.Store, b *busha.Client) *service.Service {
	return service.NewService(s, b)
}
