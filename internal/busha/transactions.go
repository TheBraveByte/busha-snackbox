package busha

import (
	"context"
	"net/http"
)

type TransactionsClient struct{ c *Client }

type Transaction struct {
	ID             string            `json:"id"`
	Object         string            `json:"object,omitempty"`
	Type           TransactionType   `json:"type"`
	Status         TransactionStatus `json:"status"`
	Amount         string            `json:"amount"`
	Currency       string            `json:"currency"`
	Description    string            `json:"description,omitempty"`
	SubDescription string            `json:"sub_description,omitempty"`
	IsCredit       bool              `json:"is_credit"`
	IsFiat         bool              `json:"is_fiat,omitempty"`
	Reference      string            `json:"reference,omitempty"`
	CreatedAt      string            `json:"created_at,omitempty"`
}

func (s *TransactionsClient) Get(ctx context.Context, id string, opts ...RequestOption) (*Transaction, error) {
	return do[Transaction](ctx, s.c, http.MethodGet, "/v1/transactions/"+id, nil, nil, opts...)
}
func (s *TransactionsClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]Transaction, error) {
	return do[[]Transaction](ctx, s.c, http.MethodGet, "/v1/transactions", nil, lo.apply(nil), opts...)
}
