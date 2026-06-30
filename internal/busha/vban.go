package busha

import (
	"context"
	"net/http"
)

type VBANClient struct{ c *Client }

type VirtualBankAccount struct {
	Currency      string `json:"currency"`
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

type VBANTerms struct {
	Currency string `json:"currency"`
	Terms    string `json:"terms"`
}

func (s *VBANClient) Get(ctx context.Context, currency string, opts ...RequestOption) (*VirtualBankAccount, error) {
	return do[VirtualBankAccount](ctx, s.c, http.MethodGet, "/v1/virtual_bank_accounts/"+currency, nil, nil, opts...)
}
func (s *VBANClient) GetTerms(ctx context.Context, currency string, opts ...RequestOption) (*VBANTerms, error) {
	return do[VBANTerms](ctx, s.c, http.MethodGet, "/v1/virtual_bank_accounts/"+currency+"/terms", nil, nil, opts...)
}
