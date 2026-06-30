package busha

import (
	"context"
	"net/http"
	"net/url"
)

type PayClient struct{ c *Client }

type PayLookup struct {
	Username  string           `json:"username,omitempty"`
	Currency  string           `json:"currency,omitempty"`
	Addresses []DepositAddress `json:"addresses,omitempty"`
}

func (s *PayClient) LookupByUsername(ctx context.Context, handle, currency string, opts ...RequestOption) (*PayLookup, error) {
	q := url.Values{}
	if currency != "" {
		q.Set("currency", currency)
	}
	return do[PayLookup](ctx, s.c, http.MethodGet, "/v1/pay/"+handle, nil, q, opts...)
}
