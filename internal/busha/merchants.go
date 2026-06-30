package busha

import (
	"context"
	"net/http"
)

type MerchantsClient struct{ c *Client }

type Merchant struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	PublicKey string `json:"public_key,omitempty"`
	Logo      string `json:"logo,omitempty"`
	Email     string `json:"email,omitempty"`
}

func (s *MerchantsClient) GetByPublicKey(ctx context.Context, opts ...RequestOption) (*Merchant, error) {
	opts = append([]RequestOption{WithPublicKeyOnly()}, opts...)
	return do[Merchant](ctx, s.c, http.MethodGet, "/v1/merchants", nil, nil, opts...)
}
