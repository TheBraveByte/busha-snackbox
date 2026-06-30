package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrDuplicateEmail  = errors.New("customer with this email already exists")
)

type Customer struct {
	ID              string `json:"id"`
	Email           string `json:"email"`
	Name            string `json:"name"`
	BushaCustomerID string `json:"busha_customer_id,omitempty"`
	CreatedAt       string `json:"created_at"`
}

type Order struct {
	ID               string      `json:"id"`
	CustomerID       string      `json:"customer_id,omitempty"`
	Email            string      `json:"email,omitempty"`
	Items            []LineItem  `json:"items"`
	Total            int64       `json:"total"`
	Currency         string      `json:"currency"`
	Status           string      `json:"status"`
	PaymentRequestID string      `json:"payment_request_id,omitempty"`
	CheckoutURL      string      `json:"checkout_url,omitempty"`
	PaymentBank      *PaymentBank `json:"payment_bank,omitempty"`
	CreatedAt        string      `json:"created_at"`
}

type PaymentBank struct {
	AccountNumber string `json:"account_number"`
	BankName      string `json:"bank_name"`
	AccountName   string `json:"account_name"`
	ExpiresAt     string `json:"expires_at,omitempty"`
}

type LineItem struct {
	ItemID   string `json:"item_id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Quantity int    `json:"quantity"`
}

type data struct {
	Customers []Customer `json:"customers"`
	Orders    []Order    `json:"orders"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	d    data
}

func New(path string) (*Store, error) {
	s := &Store{path: path}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			s.d = data{Customers: []Customer{}, Orders: []Order{}}
			return s.flush()
		}
		return err
	}
	return json.Unmarshal(raw, &s.d)
}

func (s *Store) flush() error {
	raw, err := json.MarshalIndent(s.d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, raw, 0644)
}

// Customers

func (s *Store) CreateCustomer(email, name string) (*Customer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, c := range s.d.Customers {
		if c.Email == email {
			return nil, ErrDuplicateEmail
		}
	}
	c := Customer{
		ID:        newID("cust_"),
		Email:     email,
		Name:      name,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	s.d.Customers = append(s.d.Customers, c)
	if err := s.flush(); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetCustomer(id string) (*Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.d.Customers {
		if s.d.Customers[i].ID == id {
			return &s.d.Customers[i], nil
		}
	}
	return nil, ErrNotFound
}

func (s *Store) GetCustomerByEmail(email string) (*Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.d.Customers {
		if s.d.Customers[i].Email == email {
			return &s.d.Customers[i], nil
		}
	}
	return nil, ErrNotFound
}

func (s *Store) ListCustomers() []Customer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Customer, len(s.d.Customers))
	copy(out, s.d.Customers)
	return out
}

func (s *Store) UpdateCustomer(id string, fn func(*Customer)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.d.Customers {
		if s.d.Customers[i].ID == id {
			fn(&s.d.Customers[i])
			return s.flush()
		}
	}
	return ErrNotFound
}

func (s *Store) DeleteCustomer(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.d.Customers {
		if s.d.Customers[i].ID == id {
			s.d.Customers = append(s.d.Customers[:i], s.d.Customers[i+1:]...)
			return s.flush()
		}
	}
	return ErrNotFound
}

// Orders

func (s *Store) SaveOrder(o *Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.d.Orders {
		if s.d.Orders[i].ID == o.ID {
			s.d.Orders[i] = *o
			return s.flush()
		}
	}
	s.d.Orders = append(s.d.Orders, *o)
	return s.flush()
}

func (s *Store) GetOrder(id string) (*Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.d.Orders {
		if s.d.Orders[i].ID == id {
			cp := s.d.Orders[i]
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *Store) ListOrders() []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Order, len(s.d.Orders))
	copy(out, s.d.Orders)
	return out
}

func (s *Store) ListOrdersByCustomer(customerID string) []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Order
	for _, o := range s.d.Orders {
		if o.CustomerID == customerID {
			out = append(out, o)
		}
	}
	return out
}

func (s *Store) ListOrdersByEmail(email string) []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Order
	for _, o := range s.d.Orders {
		if o.Email == email {
			out = append(out, o)
		}
	}
	return out
}

func (s *Store) GetOrderByPaymentRequestID(prID string) (*Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.d.Orders {
		if s.d.Orders[i].PaymentRequestID == prID {
			cp := s.d.Orders[i]
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func newID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}
