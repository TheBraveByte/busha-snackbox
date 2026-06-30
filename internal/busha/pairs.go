package busha

import (
	"context"
	"net/http"
	"net/url"
)

type PairsClient struct{ c *Client }

type Pair struct {
	ID      string `json:"id,omitempty"`
	Base    string `json:"base"`
	Counter string `json:"counter"`
	Rate    string `json:"rate,omitempty"`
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
