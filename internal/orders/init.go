package orders

import (
	"github.com/iamyak/snackbox/internal/busha"
	catalogSvc "github.com/iamyak/snackbox/internal/catalog/service"
	"github.com/iamyak/snackbox/internal/orders/repository"
	"github.com/iamyak/snackbox/internal/orders/service"
	"github.com/iamyak/snackbox/internal/store"
)

func NewService(repo *repository.Repository, b *busha.Client, c *catalogSvc.Service, db *store.Store) *service.Service {
	return service.NewService(repo, b, c, db)
}
