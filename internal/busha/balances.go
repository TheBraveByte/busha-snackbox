package busha

import (
	"context"
	"net/http"
)

type BalancesClient struct{ c *Client }

type BalanceAmount struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Fiat     *Money `json:"fiat,omitempty"`
}

type Balance struct {
	ID          string         `json:"id"`
	Currency    string         `json:"currency"`
	Name        string         `json:"name,omitempty"`
	Type        string         `json:"type,omitempty"`
	Available   *BalanceAmount `json:"available,omitempty"`
	Pending     *BalanceAmount `json:"pending,omitempty"`
	Savings     *BalanceAmount `json:"savings,omitempty"`
	Investments *BalanceAmount `json:"investments,omitempty"`
	Total       *BalanceAmount `json:"total,omitempty"`
}

type CreateBalanceInput struct {
	Currency string `json:"currency"`
}

func (s *BalancesClient) Create(ctx context.Context, in CreateBalanceInput, opts ...RequestOption) (*Balance, error) {
	return do[Balance](ctx, s.c, http.MethodPost, "/v1/balances", in, nil, opts...)
}
func (s *BalancesClient) List(ctx context.Context, opts ...RequestOption) (*[]Balance, error) {
	return do[[]Balance](ctx, s.c, http.MethodGet, "/v1/balances", nil, nil, opts...)
}

func (s *BalancesClient) Get(ctx context.Context, idOrCode string, opts ...RequestOption) (*Balance, error) {
	return do[Balance](ctx, s.c, http.MethodGet, "/v1/balances/"+idOrCode, nil, nil, opts...)
}
