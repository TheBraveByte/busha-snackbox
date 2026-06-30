package repository

import (
	"github.com/iamyak/snackbox/internal/store"
)

type Repository struct {
	store *store.Store
}

func NewRepository(s *store.Store) *Repository { return &Repository{store: s} }

func (r *Repository) SaveOrder(o *store.Order) error {
	return r.store.SaveOrder(o)
}

func (r *Repository) FindOrder(id string) (*store.Order, error) {
	return r.store.GetOrder(id)
}

func (r *Repository) ListOrders() []store.Order {
	return r.store.ListOrders()
}

func (r *Repository) ListOrdersByCustomer(customerID string) []store.Order {
	return r.store.ListOrdersByCustomer(customerID)
}

func (r *Repository) ListOrdersByEmail(email string) []store.Order {
	return r.store.ListOrdersByEmail(email)
}
