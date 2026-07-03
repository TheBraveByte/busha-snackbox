package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/iamyak/snackbox/internal/busha"
	catalogSvc "github.com/iamyak/snackbox/internal/catalog/service"
	"github.com/iamyak/snackbox/internal/orders/repository"
	"github.com/iamyak/snackbox/internal/orders/types"
	"github.com/iamyak/snackbox/internal/store"
)

var (
	ErrEmptyCart    = errors.New("cart is empty")
	ErrTooManyItems = errors.New("maximum 20 items per order")
	ErrInvalidEmail = errors.New("invalid email")
	ErrInvalidQty   = errors.New("quantity must be between 1 and 100")
)

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type CartLine struct {
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
}

type Service struct {
	repo        *repository.Repository
	busha       *busha.Client
	catalog     *catalogSvc.Service
	db          *store.Store
	checkoutURL string
}

func NewService(repo *repository.Repository, b *busha.Client, c *catalogSvc.Service, db *store.Store) *Service {
	return &Service{repo: repo, busha: b, catalog: c, db: db, checkoutURL: "https://staging.pay.busha.co"}
}

func (s *Service) SetCheckoutBaseURL(u string) { s.checkoutURL = u }

func (s *Service) buildCheckoutURL(reference string) string {
	return s.checkoutURL + "/charges/" + reference
}

func (s *Service) Create(ctx context.Context, lines []CartLine, email string) (*store.Order, error) {
	if len(lines) == 0 {
		return nil, ErrEmptyCart
	}
	if len(lines) > 20 {
		return nil, ErrTooManyItems
	}
	if !emailRe.MatchString(email) {
		return nil, ErrInvalidEmail
	}

	order := &store.Order{
		ID:        newID(),
		Email:     email,
		Currency:  "NGN",
		Status:    types.StatusPending,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	if cust, err := s.db.GetCustomerByEmail(email); err == nil {
		order.CustomerID = cust.ID
	}

	for _, l := range lines {
		if l.Quantity <= 0 || l.Quantity > 100 {
			return nil, ErrInvalidQty
		}
		it, err := s.catalog.Get(l.ItemID)
		if err != nil {
			return nil, fmt.Errorf("item %s: %w", l.ItemID, err)
		}
		order.Items = append(order.Items, store.LineItem{
			ItemID: it.ID, Name: it.Name, Price: it.Price, Quantity: l.Quantity,
		})
		order.Total += it.Price * int64(l.Quantity)
	}

	pr, err := s.busha.PaymentRequests.Create(ctx, busha.PaymentRequestInput{
		SourceCurrency: string(busha.CurrencyNGN),
		TargetCurrency: string(busha.CurrencyNGN),
		SourceAmount:   strconv.FormatInt(order.Total, 10),
		PayIn:          &busha.PayIn{Type: busha.PayInTemporaryBankAccount},
		AdditionalInfo: map[string]string{
			"email":  email,
			"name":   "Snackbox order",
			"source": "snackbox-web",
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create payment request: %w", err)
	}
	order.PaymentRequestID = pr.ID
	if pr.CheckoutURL != "" {
		order.CheckoutURL = pr.CheckoutURL
	} else if pr.Reference != "" {
		order.CheckoutURL = s.buildCheckoutURL(pr.Reference)
	}
	if pr.PayInResponse != nil && pr.PayInResponse.RecipientDetails != nil {
		order.PaymentBank = &store.PaymentBank{
			AccountNumber: pr.PayInResponse.RecipientDetails.AccountNumber,
			BankName:      pr.PayInResponse.RecipientDetails.BankName,
			AccountName:   pr.PayInResponse.RecipientDetails.AccountName,
			ExpiresAt:     pr.PayInResponse.ExpiresAt,
		}
	}
	_ = s.repo.SaveOrder(order)
	return order, nil
}

func (s *Service) List() []store.Order {
	return s.repo.ListOrders()
}

func (s *Service) ListByEmail(email string) []store.Order {
	return s.repo.ListOrdersByEmail(email)
}

func (s *Service) Get(ctx context.Context, id string) (*store.Order, error) {
	o, err := s.repo.FindOrder(id)
	if err != nil {
		return nil, err
	}
	if o.Status == types.StatusPending && o.PaymentRequestID != "" {
		created, _ := time.Parse(time.RFC3339, o.CreatedAt)
		if time.Since(created) < 30*time.Minute {
			pr, err := s.busha.PaymentRequests.Get(ctx, o.PaymentRequestID)
			if err == nil {
				applyBushaStatus(o, pr.Status)
				_ = s.repo.SaveOrder(o)
			}
		}
	}
	return o, nil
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

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "ord_" + hex.EncodeToString(b)
}
