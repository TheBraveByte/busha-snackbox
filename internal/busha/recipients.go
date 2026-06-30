package busha

import (
	"context"
	"net/http"
)

type RecipientsClient struct{ c *Client }

type RecipientInput struct {
	Currency      string        `json:"currency"`
	CountryCode   string        `json:"country_code"`
	Type          RecipientType `json:"type"` // ngn_bank | crypto_address | ...
	BankName      string        `json:"bank_name,omitempty"`
	BankCode      string        `json:"bank_code,omitempty"`
	AccountNumber string        `json:"account_number,omitempty"`
	AccountName   string        `json:"account_name,omitempty"`
	Address       string        `json:"address,omitempty"`
	Network       string        `json:"network,omitempty"`
}

type Recipient struct {
	ID            string        `json:"id"`
	Currency      string        `json:"currency"`
	Type          RecipientType `json:"type"`
	BankName      string        `json:"bank_name,omitempty"`
	BankCode      string        `json:"bank_code,omitempty"`
	AccountNumber string        `json:"account_number,omitempty"`
	AccountName   string        `json:"account_name,omitempty"`
}

type ResolveBankAccountInput struct {
	CountryID     string          `json:"country_id"`
	CurrencyID    string          `json:"currency_id"`
	Channel       TransferChannel `json:"channel"` // bank_transfer
	AccountNumber string          `json:"account_number"`
	BankCode      string          `json:"bank_code"`
}

type ResolvedBankAccount struct {
	AccountName   string `json:"account_name"`
	AccountNumber string `json:"account_number"`
	BankCode      string `json:"bank_code"`
}

func (s *RecipientsClient) Create(ctx context.Context, in RecipientInput, opts ...RequestOption) (*Recipient, error) {
	return do[Recipient](ctx, s.c, http.MethodPost, "/v1/recipients", in, nil, opts...)
}
func (s *RecipientsClient) Get(ctx context.Context, id string, opts ...RequestOption) (*Recipient, error) {
	return do[Recipient](ctx, s.c, http.MethodGet, "/v1/recipients/"+id, nil, nil, opts...)
}
func (s *RecipientsClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]Recipient, error) {
	return do[[]Recipient](ctx, s.c, http.MethodGet, "/v1/recipients", nil, lo.apply(nil), opts...)
}
func (s *RecipientsClient) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	_, err := do[struct{}](ctx, s.c, http.MethodDelete, "/v1/recipients/"+id, nil, nil, opts...)
	return err
}
func (s *RecipientsClient) ResolveBankAccount(ctx context.Context, in ResolveBankAccountInput, opts ...RequestOption) (*ResolvedBankAccount, error) {
	return do[ResolvedBankAccount](ctx, s.c, http.MethodPost, "/v1/recipients/resolve-bank-account", in, nil, opts...)
}
