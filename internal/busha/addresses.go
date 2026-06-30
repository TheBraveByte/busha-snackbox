package busha

import (
	"context"
	"net/http"
)

type AddressesClient struct{ c *Client }

type DepositAddress struct {
	Currency string `json:"currency"`
	Network  string `json:"network"`
	Address  string `json:"address"`
	Memo     string `json:"memo,omitempty"`
	QRCode   string `json:"qr_code,omitempty"`
}

type RegenerateAddressInput struct {
	Currency string `json:"currency"`
	Network  string `json:"network"`
}

func (s *AddressesClient) Get(ctx context.Context, currency string, opts ...RequestOption) (*DepositAddress, error) {
	return do[DepositAddress](ctx, s.c, http.MethodGet, "/v1/addresses/"+currency, nil, nil, opts...)
}
func (s *AddressesClient) Regenerate(ctx context.Context, in RegenerateAddressInput, opts ...RequestOption) (*DepositAddress, error) {
	return do[DepositAddress](ctx, s.c, http.MethodPost, "/v1/addresses/regenerate", in, nil, opts...)
}
