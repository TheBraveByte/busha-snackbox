package busha

import (
	"context"
	"net/http"
)

type PaymentRequestsClient struct{ c *Client }

type PayIn struct {
	Type    string `json:"type"`
	Network string `json:"network,omitempty"`
}

type PaymentRequestInput struct {
	SourceCurrency string            `json:"source_currency"`
	TargetCurrency string            `json:"target_currency"`
	SourceAmount   string            `json:"source_amount,omitempty"`
	PayIn          *PayIn            `json:"pay_in,omitempty"`
	AdditionalInfo map[string]string `json:"additional_info,omitempty"`
}

const (
	PayInTemporaryBankAccount = "temporary_bank_account"
	PayInBalance              = "balance"
	PayInAddress              = "address"
)

type PaymentRequest struct {
	ID             string               `json:"id"`
	Type           string               `json:"type,omitempty"`
	Status         PaymentRequestStatus `json:"status"`
	SourceAmount   string               `json:"source_amount"`
	SourceCurrency string               `json:"source_currency"`
	TargetAmount   string               `json:"target_amount,omitempty"`
	TargetCurrency string               `json:"target_currency,omitempty"`
	CheckoutURL    string               `json:"checkout_url,omitempty"`
	PayInResponse  *PayInResponse       `json:"pay_in,omitempty"`
	Reference      string               `json:"reference,omitempty"`
	CreatedAt      string               `json:"created_at,omitempty"`
}

type PayInResponse struct {
	Type             string            `json:"type"`
	ExpiresAt        string            `json:"expires_at,omitempty"`
	RecipientDetails *RecipientDetails `json:"recipient_details,omitempty"`
}

type RecipientDetails struct {
	AccountNumber string `json:"account_number"`
	BankName      string `json:"bank_name"`
	AccountName   string `json:"account_name"`
	BankCode      string `json:"bank_code,omitempty"`
}

type FinalizeInput struct {
	Code string `json:"code"`
}

func (s *PaymentRequestsClient) Create(ctx context.Context, in PaymentRequestInput, opts ...RequestOption) (*PaymentRequest, error) {
	return do[PaymentRequest](ctx, s.c, http.MethodPost, "/v1/payments/requests", in, nil, opts...)
}
func (s *PaymentRequestsClient) Get(ctx context.Context, id string, opts ...RequestOption) (*PaymentRequest, error) {
	return do[PaymentRequest](ctx, s.c, http.MethodGet, "/v1/payments/requests/"+id, nil, nil, opts...)
}
func (s *PaymentRequestsClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]PaymentRequest, error) {
	return do[[]PaymentRequest](ctx, s.c, http.MethodGet, "/v1/payments/requests", nil, lo.apply(nil), opts...)
}
func (s *PaymentRequestsClient) Finalize(ctx context.Context, id string, in FinalizeInput, opts ...RequestOption) (*PaymentRequest, error) {
	return do[PaymentRequest](ctx, s.c, http.MethodPost, "/v1/payments/requests/"+id+"/finalize", in, nil, opts...)
}
