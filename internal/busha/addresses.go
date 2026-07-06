package busha

import (
	"context"
	"net/http"
)

type AddressesClient struct{ c *Client }

type DepositAddress struct {
	Currency       string `json:"currency"`
	Network        string `json:"network"`
	NetworkName    string `json:"network_display_name,omitempty"`
	Address        string `json:"address"`
	Memo           string `json:"memo,omitempty"`
	MemoRequired   bool   `json:"memo_required,omitempty"`
	MinimumDeposit string `json:"minimum_deposit,omitempty"`
	// QRData is a base64 data-URI PNG; the live field is qr_data, not qr_code.
	QRData string `json:"qr_data,omitempty"`
}

type RegenerateAddressInput struct {
	Currency string `json:"currency"`
	Network  string `json:"network"`
}

// Get returns the primary deposit address for a currency. The API returns a
// list (one entry per network); we surface the first.
func (s *AddressesClient) Get(ctx context.Context, currency string, opts ...RequestOption) (*DepositAddress, error) {
	list, err := do[[]DepositAddress](ctx, s.c, http.MethodGet, "/v1/addresses/"+currency, nil, nil, opts...)
	if err != nil {
		return nil, err
	}
	if list == nil || len(*list) == 0 {
		return nil, nil
	}
	addr := (*list)[0]
	return &addr, nil
}
func (s *AddressesClient) Regenerate(ctx context.Context, in RegenerateAddressInput, opts ...RequestOption) (*DepositAddress, error) {
	return do[DepositAddress](ctx, s.c, http.MethodPost, "/v1/addresses/regenerate", in, nil, opts...)
}
