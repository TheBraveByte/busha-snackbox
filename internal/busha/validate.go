package busha

import (
	"context"
	"net/http"
)

type ValidateClient struct{ c *Client }

type ValidateAddressInput struct {
	Type     string `json:"type"` // "address"
	Currency string `json:"currency"`
	Address  string `json:"address"`
	Network  string `json:"network"`
	Memo     string `json:"memo,omitempty"`
}

type ValidationResult struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message,omitempty"`
}

func (s *ValidateClient) Address(ctx context.Context, in ValidateAddressInput, opts ...RequestOption) (*ValidationResult, error) {
	return do[ValidationResult](ctx, s.c, http.MethodPost, "/v1/validate", in, nil, opts...)
}
