package busha

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// ErrNoPairFound is returned when no trading pair matches the requested currencies.
var ErrNoPairFound = errors.New("no trading pair found for the given currencies")

type PairsClient struct{ c *Client }

type Pair struct {
	ID                  string `json:"id,omitempty"`
	Base                string `json:"base"`
	BaseCurrencyName    string `json:"base_currency_name,omitempty"`
	Counter             string `json:"counter"`
	CounterCurrencyName string `json:"counter_currency_name,omitempty"`
	Type                string `json:"type,omitempty"`
	// BuyPrice / SellPrice are objects in the live API ({amount, currency}),
	// not the plain "rate" string the docs imply.
	BuyPrice        *Money `json:"buy_price,omitempty"`
	SellPrice       *Money `json:"sell_price,omitempty"`
	IsBuySupported  bool   `json:"is_buy_supported,omitempty"`
	IsSellSupported bool   `json:"is_sell_supported,omitempty"`
}

type ListPairsOptions struct {
	Base    string
	Counter string
	Sort    string
}

func (s *PairsClient) List(ctx context.Context, in ListPairsOptions, opts ...RequestOption) (*[]Pair, error) {
	q := url.Values{}
	if in.Base != "" {
		q.Set("base", in.Base)
	}
	if in.Counter != "" {
		q.Set("counter", in.Counter)
	}
	if in.Sort != "" {
		q.Set("sort", in.Sort)
	}
	return do[[]Pair](ctx, s.c, http.MethodGet, "/v1/pairs", nil, q, opts...)
}
