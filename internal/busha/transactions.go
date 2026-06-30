package busha

import (
	"context"
	"net/http"
)

type TransactionsClient struct{ c *Client }

type Transaction struct {
	ID        string            `json:"id"`
	Type      TransactionType   `json:"type"`
	Status    TransactionStatus `json:"status"`
	Amount    string            `json:"amount"`
	Currency  string            `json:"currency"`
	Reference string            `json:"reference,omitempty"`
	CreatedAt string            `json:"created_at,omitempty"`
}

func (s *TransactionsClient) Get(ctx context.Context, id string, opts ...RequestOption) (*Transaction, error) {
	return do[Transaction](ctx, s.c, http.MethodGet, "/v1/transactions/"+id, nil, nil, opts...)
}
func (s *TransactionsClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]Transaction, error) {
	return do[[]Transaction](ctx, s.c, http.MethodGet, "/v1/transactions", nil, lo.apply(nil), opts...)
}
