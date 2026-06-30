package busha

import (
	"context"
	"net/http"
)

type TransfersClient struct{ c *Client }

type TransferInput struct {
	QuoteID string `json:"quote_id"`
}

type Transfer struct {
	ID        string         `json:"id"`
	QuoteID   string         `json:"quote_id"`
	Status    TransferStatus `json:"status"`
	Reference string         `json:"reference,omitempty"`
	CreatedAt string         `json:"created_at,omitempty"`
}

func (s *TransfersClient) Create(ctx context.Context, in TransferInput, opts ...RequestOption) (*Transfer, error) {
	return do[Transfer](ctx, s.c, http.MethodPost, "/v1/transfers", in, nil, opts...)
}
func (s *TransfersClient) Get(ctx context.Context, id string, opts ...RequestOption) (*Transfer, error) {
	return do[Transfer](ctx, s.c, http.MethodGet, "/v1/transfers/"+id, nil, nil, opts...)
}
func (s *TransfersClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]Transfer, error) {
	return do[[]Transfer](ctx, s.c, http.MethodGet, "/v1/transfers", nil, lo.apply(nil), opts...)
}
