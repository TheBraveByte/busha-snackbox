package busha

import (
	"context"
	"net/http"
	"net/url"
)

type BanksClient struct{ c *Client }

type Bank struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Country  string `json:"country,omitempty"`
	Currency string `json:"currency,omitempty"`
}

type ListBanksOptions struct {
	Country  string
	Currency string
}

func (s *BanksClient) List(ctx context.Context, in ListBanksOptions, opts ...RequestOption) (*[]Bank, error) {
	q := url.Values{}
	if in.Country != "" {
		q.Set("country", in.Country)
	}
	if in.Currency != "" {
		q.Set("currency", in.Currency)
	}
	return do[[]Bank](ctx, s.c, http.MethodGet, "/v1/banks", nil, q, opts...)
}
