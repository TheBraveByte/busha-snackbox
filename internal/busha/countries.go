package busha

import (
	"context"
	"net/http"
)

type CountriesClient struct{ c *Client }

type Country struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Code     string `json:"code,omitempty"`
	Currency string `json:"currency,omitempty"`
}

func (s *CountriesClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]Country, error) {
	return do[[]Country](ctx, s.c, http.MethodGet, "/v1/countries", nil, lo.apply(nil), opts...)
}
