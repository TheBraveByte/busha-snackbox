package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/payouts/types"
)

var ErrEmptyRecipient = errors.New("recipient_id is required")

type Service struct {
	b *busha.Client

	banksMu      sync.Mutex
	banksCache   []types.BankSummary
	banksFetched time.Time
}

func NewService(b *busha.Client) *Service { return &Service{b: b} }

func (s *Service) Resolve(ctx context.Context, in types.ResolveRequest) (*types.ResolveResponse, error) {
	r, err := s.b.Recipients.ResolveBankAccount(ctx, busha.ResolveBankAccountInput{
		CountryID:     string(busha.CountryCodeNG),
		CurrencyID:    string(busha.CurrencyNGN),
		Channel:       busha.TransferChannelBankTransfer,
		AccountNumber: in.AccountNumber,
		BankCode:      in.BankCode,
	})
	if err != nil {
		return nil, err
	}
	return &types.ResolveResponse{AccountName: r.AccountName}, nil
}

func (s *Service) CreateRecipient(ctx context.Context, in types.CreateRecipientRequest) (*types.CreateRecipientResponse, error) {
	currency := in.Currency
	if currency == "" {
		currency = string(busha.CurrencyNGN)
	}
	r, err := s.b.Recipients.Create(ctx, busha.RecipientInput{
		Currency:      currency,
		CountryCode:   string(busha.CountryCodeNG),
		Type:          busha.RecipientTypeNGNBank,
		BankName:      in.BankName,
		BankCode:      in.BankCode,
		AccountNumber: in.AccountNumber,
		AccountName:   in.AccountName,
	})
	if err != nil {
		return nil, err
	}
	return &types.CreateRecipientResponse{RecipientID: r.ID}, nil
}

func (s *Service) Banks(ctx context.Context) ([]types.BankSummary, error) {
	s.banksMu.Lock()
	defer s.banksMu.Unlock()
	if len(s.banksCache) > 0 && time.Since(s.banksFetched) < time.Hour {
		return s.banksCache, nil
	}
	bs, err := s.b.Banks.List(ctx, busha.ListBanksOptions{
		Country:  string(busha.CountryCodeNG),
		Currency: string(busha.CurrencyNGN),
	})
	if err != nil {
		return nil, err
	}
	out := make([]types.BankSummary, 0, len(*bs))
	for _, b := range *bs {
		out = append(out, types.BankSummary{Code: b.Code, Name: b.Name})
	}
	s.banksCache = out
	s.banksFetched = time.Now()
	return out, nil
}

func (s *Service) Payout(ctx context.Context, in types.PayoutRequest) (*types.PayoutResponse, error) {
	if in.RecipientID == "" {
		return nil, ErrEmptyRecipient
	}
	q, err := s.b.Quotes.Create(ctx, busha.QuoteInput{
		SourceCurrency: string(busha.CurrencyNGN),
		TargetCurrency: string(busha.CurrencyNGN),
		SourceAmount:   in.Amount,
		PayOut:         &busha.PayOut{Type: busha.PayOutTypeBankTransfer, RecipientID: in.RecipientID},
	})
	if err != nil {
		return nil, err
	}
	t, err := s.b.Transfers.Create(ctx, busha.TransferInput{QuoteID: q.ID})
	if err != nil {
		return nil, err
	}
	return &types.PayoutResponse{TransferID: t.ID, Status: string(t.Status), QuoteID: q.ID}, nil
}

func (s *Service) GetTransfer(ctx context.Context, id string) (*busha.Transfer, error) {
	return s.b.Transfers.Get(ctx, id)
}
