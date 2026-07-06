package service

import (
	"context"
	"errors"
	"strings"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/exchange/types"
)

var (
	ErrPairRequired     = errors.New("base and counter currencies are required")
	ErrNoPair           = errors.New("no trading pair found for the given currencies")
	ErrAmountRequired   = errors.New("source amount is required")
	ErrRecipientNeeded  = errors.New("a recipient is required to execute a conversion")
	ErrCurrencyRequired = errors.New("source and target currencies are required")
)

type Service struct {
	b *busha.Client
}

func NewService(b *busha.Client) *Service { return &Service{b: b} }

// Rate returns the live buy/sell price for a base/counter pair (e.g. BTC/NGN).
func (s *Service) Rate(ctx context.Context, base, counter string) (*types.Rate, error) {
	base, counter = strings.ToUpper(base), strings.ToUpper(counter)
	if base == "" || counter == "" {
		return nil, ErrPairRequired
	}
	pairs, err := s.b.Pairs.List(ctx, busha.ListPairsOptions{Base: base, Counter: counter})
	if err != nil {
		return nil, err
	}
	if pairs == nil || len(*pairs) == 0 {
		return nil, ErrNoPair
	}
	p := (*pairs)[0]
	r := &types.Rate{
		Pair:    p.ID,
		Base:    p.Base,
		Counter: p.Counter,
		BuyOK:   p.IsBuySupported,
		SellOK:  p.IsSellSupported,
	}
	if p.BuyPrice != nil {
		r.BuyPrice = p.BuyPrice.Amount
	}
	if p.SellPrice != nil {
		r.SellPrice = p.SellPrice.Amount
	}
	return r, nil
}

// Preview quotes a conversion using the unauthenticated endpoint — no recipient
// needed and it sidesteps the self-transfer restriction, so it is safe for
// live "as you type" pricing.
func (s *Service) Preview(ctx context.Context, in types.PreviewRequest) (*types.Preview, error) {
	if in.SourceCurrency == "" || in.TargetCurrency == "" {
		return nil, ErrCurrencyRequired
	}
	if in.SourceAmount == "" {
		return nil, ErrAmountRequired
	}
	q, err := s.b.Quotes.CreateUnauthenticated(ctx, busha.QuoteInput{
		SourceCurrency: strings.ToUpper(in.SourceCurrency),
		TargetCurrency: strings.ToUpper(in.TargetCurrency),
		SourceAmount:   in.SourceAmount,
	})
	if err != nil {
		return nil, err
	}
	return toPreview(q), nil
}

// Execute converts and pays out to a recipient. It creates an authenticated
// quote with a payout target, then fires the transfer.
func (s *Service) Execute(ctx context.Context, in types.ExecuteRequest) (*types.Execute, error) {
	if in.SourceCurrency == "" || in.TargetCurrency == "" {
		return nil, ErrCurrencyRequired
	}
	if in.SourceAmount == "" {
		return nil, ErrAmountRequired
	}
	if in.RecipientID == "" {
		return nil, ErrRecipientNeeded
	}
	q, err := s.b.Quotes.Create(ctx, busha.QuoteInput{
		SourceCurrency: strings.ToUpper(in.SourceCurrency),
		TargetCurrency: strings.ToUpper(in.TargetCurrency),
		SourceAmount:   in.SourceAmount,
		PayOut:         &busha.PayOut{Type: busha.PayOutTypeBankTransfer, RecipientID: in.RecipientID},
	})
	if err != nil {
		return nil, err
	}
	t, err := s.b.Transfers.Create(ctx, busha.TransferInput{QuoteID: q.ID})
	if err != nil {
		return nil, err
	}
	return &types.Execute{QuoteID: q.ID, TransferID: t.ID, Status: string(t.Status)}, nil
}

func toPreview(q *busha.Quote) *types.Preview {
	p := &types.Preview{
		QuoteID:        q.ID,
		SourceCurrency: q.SourceCurrency,
		TargetCurrency: q.TargetCurrency,
		SourceAmount:   q.SourceAmount,
		TargetAmount:   q.TargetAmount,
		ExpiresAt:      q.ExpiresAt,
		Fees:           []types.Fee{},
	}
	if q.Rate != nil {
		p.Rate = q.Rate.Rate
		p.RateExplained = q.Rate.RateExplained
	}
	for _, f := range q.Fees {
		fee := types.Fee{Name: f.Name}
		if f.Amount != nil {
			fee.Amount = f.Amount.Amount
			fee.Currency = f.Amount.Currency
		}
		p.Fees = append(p.Fees, fee)
	}
	return p
}
