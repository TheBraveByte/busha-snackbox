package busha

import (
	"context"
	"net/http"
	"net/url"
)

type QuotesClient struct{ c *Client }

type PayOut struct {
	Type        PayOutType `json:"type"`
	RecipientID string     `json:"recipient_id,omitempty"`
}

type QuoteInput struct {
	SourceCurrency string  `json:"source_currency"`
	TargetCurrency string  `json:"target_currency"`
	SourceAmount   string  `json:"source_amount,omitempty"`
	TargetAmount   string  `json:"target_amount,omitempty"`
	ReversalPolicy string  `json:"reversal_policy,omitempty"`
	PayOut         *PayOut `json:"pay_out,omitempty"`
}

type Quote struct {
	ID             string      `json:"id"`
	SourceCurrency string      `json:"source_currency"`
	TargetCurrency string      `json:"target_currency"`
	SourceAmount   string      `json:"source_amount"`
	TargetAmount   string      `json:"target_amount"`
	Rate           string      `json:"rate,omitempty"`
	Fee            string      `json:"fee,omitempty"`
	ExpiresAt      string      `json:"expires_at,omitempty"`
	Status         QuoteStatus `json:"status,omitempty"`
}

type PaymentOption struct {
	Type     PaymentOptionType `json:"type"`
	Currency string            `json:"currency"`
	Amount   string            `json:"amount,omitempty"`
}

type ListPaymentOptionsInput struct {
	Currency string
	Type     PaymentOptionType
	Amount   string
}

func (s *QuotesClient) Create(ctx context.Context, in QuoteInput, opts ...RequestOption) (*Quote, error) {
	return do[Quote](ctx, s.c, http.MethodPost, "/v1/quotes", in, nil, opts...)
}

func (s *QuotesClient) CreateUnauthenticated(ctx context.Context, in QuoteInput) (*Quote, error) {
	return do[Quote](ctx, s.c, http.MethodPost, "/v1/quotes/unauthenticated", in, nil, WithoutAuth())
}
func (s *QuotesClient) Get(ctx context.Context, id string, opts ...RequestOption) (*Quote, error) {
	return do[Quote](ctx, s.c, http.MethodGet, "/v1/quotes/"+id, nil, nil, opts...)
}
func (s *QuotesClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]Quote, error) {
	return do[[]Quote](ctx, s.c, http.MethodGet, "/v1/quotes", nil, lo.apply(nil), opts...)
}
func (s *QuotesClient) ListPaymentOptions(ctx context.Context, in ListPaymentOptionsInput, opts ...RequestOption) (*[]PaymentOption, error) {
	q := url.Values{}
	if in.Currency != "" {
		q.Set("currency", in.Currency)
	}
	if in.Type != "" {
		q.Set("type", string(in.Type))
	}
	if in.Amount != "" {
		q.Set("amount", in.Amount)
	}
	return do[[]PaymentOption](ctx, s.c, http.MethodGet, "/v1/quote/payment_options", nil, q, opts...)
}
