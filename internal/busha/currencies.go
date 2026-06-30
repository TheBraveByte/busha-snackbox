package busha

import (
	"context"
	"net/http"
	"net/url"
)

type CurrenciesClient struct{ c *Client }

type CurrencyInfo struct {
	Code     string       `json:"code"`
	Name     string       `json:"name"`
	Type     CurrencyType `json:"type"`
	Symbol   string       `json:"symbol,omitempty"`
	Decimals int          `json:"decimals,omitempty"`
}

type ListCurrenciesOptions struct {
	Type CurrencyType
	Sort SortOrder
}

func (s *CurrenciesClient) List(ctx context.Context, in ListCurrenciesOptions, opts ...RequestOption) (*[]CurrencyInfo, error) {
	q := url.Values{}
	if in.Type != "" {
		q.Set("type", string(in.Type))
	}
	if in.Sort != "" {
		q.Set("sort", string(in.Sort))
	}
	return do[[]CurrencyInfo](ctx, s.c, http.MethodGet, "/v1/currencies", nil, q, opts...)
}
func (s *CurrenciesClient) Get(ctx context.Context, code string, opts ...RequestOption) (*CurrencyInfo, error) {
	return do[CurrencyInfo](ctx, s.c, http.MethodGet, "/v1/currencies/"+code, nil, nil, opts...)
}
