package service

import (
	"context"
	"errors"
	"strings"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/subaccounts/types"
)

var ErrIDRequired = errors.New("sub-account id is required")

type Service struct {
	b *busha.Client
}

func NewService(b *busha.Client) *Service { return &Service{b: b} }

// List returns the merchant's customers as sub-accounts.
func (s *Service) List(ctx context.Context) ([]types.Account, error) {
	custs, err := s.b.Customers.List(ctx, busha.ListOptions{Limit: 50, Sort: busha.SortOrderDesc})
	if err != nil {
		return nil, err
	}
	accounts := []types.Account{}
	if custs != nil {
		for _, c := range *custs {
			accounts = append(accounts, types.Account{
				ID:        c.ID,
				Name:      displayName(c),
				Email:     c.Email,
				Type:      string(c.Type),
				Status:    string(c.Status),
				CreatedAt: c.CreatedAt,
			})
		}
	}
	return accounts, nil
}

// Balances returns a single sub-account's balances, fetched on the customer's
// behalf via the X-BU-PROFILE-ID header.
func (s *Service) Balances(ctx context.Context, customerID string) ([]types.BalanceLine, error) {
	if customerID == "" {
		return nil, ErrIDRequired
	}
	bals, err := s.b.Balances.List(ctx, busha.WithProfileID(customerID))
	if err != nil {
		return nil, err
	}
	lines := []types.BalanceLine{}
	if bals != nil {
		for _, b := range *bals {
			line := types.BalanceLine{Currency: b.Currency, Amount: "0"}
			if b.Available != nil {
				line.Amount = b.Available.Amount
				if b.Available.Fiat != nil {
					line.FiatAmount = b.Available.Fiat.Amount
				}
			}
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func displayName(c busha.Customer) string {
	if c.BusinessName != "" {
		return c.BusinessName
	}
	name := strings.TrimSpace(c.FirstName + " " + c.LastName)
	if name != "" {
		return name
	}
	return c.Email
}
