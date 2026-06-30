package service

import (
	"context"
	"errors"

	"github.com/iamyak/snackbox/internal/admin/types"
	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/store"
)

var (
	ErrEmailRequired = errors.New("email is required")
	ErrNameRequired  = errors.New("name is required")
)

type Service struct {
	store *store.Store
	busha *busha.Client
}

func NewService(s *store.Store, b *busha.Client) *Service {
	return &Service{store: s, busha: b}
}

func (s *Service) CreateCustomer(ctx context.Context, in types.CreateCustomerRequest) (*store.Customer, error) {
	if in.Email == "" {
		return nil, ErrEmailRequired
	}
	if in.Name == "" {
		return nil, ErrNameRequired
	}

	cust, err := s.store.CreateCustomer(in.Email, in.Name)
	if err != nil {
		return nil, err
	}

	bc, err := s.busha.Customers.Create(ctx, busha.CustomerInput{
		Email:            in.Email,
		FirstName:        in.Name,
		Type:             busha.CustomerTypeIndividual,
		HasAcceptedTerms: true,
		CountryID:        string(busha.CountryCodeNG),
	})
	if err != nil {
		// Store locally even if Busha fails — can link later
		return cust, nil
	}

	_ = s.store.UpdateCustomer(cust.ID, func(c *store.Customer) {
		c.BushaCustomerID = bc.ID
	})
	cust.BushaCustomerID = bc.ID
	return cust, nil
}

func (s *Service) GetCustomer(id string) (*store.Customer, error) {
	return s.store.GetCustomer(id)
}

func (s *Service) ListCustomers() []store.Customer {
	return s.store.ListCustomers()
}

func (s *Service) UpdateCustomer(id string, in types.UpdateCustomerRequest) (*store.Customer, error) {
	err := s.store.UpdateCustomer(id, func(c *store.Customer) {
		if in.Name != "" {
			c.Name = in.Name
		}
	})
	if err != nil {
		return nil, err
	}
	return s.store.GetCustomer(id)
}

func (s *Service) DeleteCustomer(id string) error {
	return s.store.DeleteCustomer(id)
}

func (s *Service) Dashboard() *types.DashboardStats {
	customers := s.store.ListCustomers()
	orders := s.store.ListOrders()
	var revenue int64
	for _, o := range orders {
		if o.Status == "paid" {
			revenue += o.Total
		}
	}
	return &types.DashboardStats{
		TotalCustomers: len(customers),
		TotalOrders:    len(orders),
		Revenue:        revenue,
		Currency:       "NGN",
	}
}

func (s *Service) CustomerOrders(customerID string) []store.Order {
	return s.store.ListOrdersByCustomer(customerID)
}
