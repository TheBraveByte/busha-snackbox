package service

import (
	"context"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/paymentlinks/types"
)

type Service struct {
	b *busha.Client
}

func NewService(b *busha.Client) *Service { return &Service{b: b} }

func (s *Service) Create(ctx context.Context, in types.CreateRequest) (*types.CreateResponse, error) {
	var extra []busha.ExtraInfoField
	if in.RequireEmail {
		// array-of-{field_name, required}, NOT object of booleans (report.md §7)
		extra = []busha.ExtraInfoField{{FieldName: "email", Required: true}}
	}
	pl, err := s.b.PaymentLinks.Create(ctx, busha.PaymentLinkInput{
		Fixed:            in.Amount != "",
		OneTime:          in.OneTime,
		Name:             in.Name,
		Title:            in.Title,
		Description:      in.Description,
		TargetCurrency:   in.Currency,
		TargetAmount:     in.Amount,
		RequireExtraInfo: extra,
	})
	if err != nil {
		return nil, err
	}
	return &types.CreateResponse{ID: pl.ID, URL: pl.URL, Status: string(pl.Status)}, nil
}

func (s *Service) Activate(ctx context.Context, id string) (*busha.PaymentLink, error) {
	return s.b.PaymentLinks.Activate(ctx, id)
}

func (s *Service) List(ctx context.Context) (*[]busha.PaymentLink, error) {
	return s.b.PaymentLinks.List(ctx, busha.ListOptions{Limit: 20, Sort: busha.SortOrderDesc})
}

func (s *Service) Get(ctx context.Context, id string) (*types.Details, error) {
	pl, err := s.b.PaymentLinks.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	count := 0
	if reqs, err := s.b.PaymentLinks.ListRequests(ctx, id, busha.ListOptions{Limit: 100}); err == nil && reqs != nil {
		count = len(*reqs)
	}
	return &types.Details{
		ID: pl.ID, Name: pl.Name, Title: pl.Title, Description: pl.Description,
		Status: string(pl.Status), Currency: pl.TargetCurrency, Amount: pl.TargetAmount,
		URL: pl.URL, RequestsCount: count,
	}, nil
}
