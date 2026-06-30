package busha

import (
	"context"
	"net/http"
)

type PaymentLinksClient struct{ c *Client }

type ExtraInfoField struct {
	FieldName string `json:"field_name"`
	Required  bool   `json:"required"`
}

type PaymentLinkInput struct {
	Fixed            bool             `json:"fixed"`
	OneTime          bool             `json:"one_time"`
	Name             string           `json:"name"`
	Title            string           `json:"title"`
	Description      string           `json:"description"`
	TargetCurrency   string           `json:"target_currency"`
	TargetAmount     string           `json:"target_amount,omitempty"`
	RequireExtraInfo []ExtraInfoField `json:"require_extra_info,omitempty"`
}

type PaymentLinkUpdateInput struct {
	Status      PaymentLinkStatus `json:"status,omitempty"`
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
}

type PaymentLink struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Title          string            `json:"title"`
	Description    string            `json:"description"`
	Status         PaymentLinkStatus `json:"status"`
	TargetCurrency string            `json:"target_currency"`
	TargetAmount   string            `json:"target_amount,omitempty"`
	URL            string            `json:"url,omitempty"`
	CreatedAt      string            `json:"created_at,omitempty"`
}

type PaymentLinkRequestInput struct {
	SourceCurrency string `json:"source_currency"`
}

func (s *PaymentLinksClient) Create(ctx context.Context, in PaymentLinkInput, opts ...RequestOption) (*PaymentLink, error) {
	return do[PaymentLink](ctx, s.c, http.MethodPost, "/v1/payments/links", in, nil, opts...)
}
func (s *PaymentLinksClient) Get(ctx context.Context, id string, opts ...RequestOption) (*PaymentLink, error) {
	return do[PaymentLink](ctx, s.c, http.MethodGet, "/v1/payments/links/"+id, nil, nil, opts...)
}
func (s *PaymentLinksClient) List(ctx context.Context, lo ListOptions, opts ...RequestOption) (*[]PaymentLink, error) {
	return do[[]PaymentLink](ctx, s.c, http.MethodGet, "/v1/payments/links", nil, lo.apply(nil), opts...)
}
func (s *PaymentLinksClient) Update(ctx context.Context, id string, in PaymentLinkUpdateInput, opts ...RequestOption) (*PaymentLink, error) {
	return do[PaymentLink](ctx, s.c, http.MethodPatch, "/v1/payments/links/"+id, in, nil, opts...)
}
func (s *PaymentLinksClient) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	_, err := do[struct{}](ctx, s.c, http.MethodDelete, "/v1/payments/links/"+id, nil, nil, opts...)
	return err
}
func (s *PaymentLinksClient) Activate(ctx context.Context, id string, opts ...RequestOption) (*PaymentLink, error) {
	return do[PaymentLink](ctx, s.c, http.MethodPost, "/v1/payments/links/"+id+"/activate", struct{}{}, nil, opts...)
}
func (s *PaymentLinksClient) CreateRequest(ctx context.Context, linkID string, in PaymentLinkRequestInput, opts ...RequestOption) (*PaymentRequest, error) {
	return do[PaymentRequest](ctx, s.c, http.MethodPost, "/v1/payments/links/"+linkID+"/requests", in, nil, opts...)
}
func (s *PaymentLinksClient) ListRequests(ctx context.Context, linkID string, lo ListOptions, opts ...RequestOption) (*[]PaymentRequest, error) {
	return do[[]PaymentRequest](ctx, s.c, http.MethodGet, "/v1/payments/links/"+linkID+"/requests", nil, lo.apply(nil), opts...)
}
