package service

import (
	"context"
	"errors"
	"strings"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/customer/types"
)

var (
	ErrEmailRequired    = errors.New("email is required")
	ErrCurrencyRequired = errors.New("source and target currencies are required")
	ErrAmountRequired   = errors.New("amount is required")
	ErrSameCurrency     = errors.New("source and target currencies must differ")
)

// cryptoCodes are the deposit currencies we surface addresses for.
var cryptoCodes = []string{"BTC", "USDT", "USDC", "ETH"}

type Service struct {
	b *busha.Client
}

func NewService(b *busha.Client) *Service { return &Service{b: b} }

// SignIn resolves a storefront customer by email, creating a Busha customer the
// first time we see them. The returned profile's ID is what we scope every
// downstream call to via X-BU-PROFILE-ID.
func (s *Service) SignIn(ctx context.Context, in types.SignInRequest) (*types.Profile, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" {
		return nil, ErrEmailRequired
	}
	if c := s.findByEmail(ctx, email); c != nil {
		return toProfile(c), nil
	}
	first, last := splitName(in.FirstName, in.LastName, email)
	created, err := s.b.Customers.Create(ctx, busha.CustomerInput{
		Type:             busha.CustomerTypeIndividual,
		Email:            email,
		CountryID:        string(busha.CountryCodeNG),
		FirstName:        first,
		LastName:         last,
		HasAcceptedTerms: true,
	})
	if err != nil {
		return nil, err
	}
	return toProfile(created), nil
}

func (s *Service) Get(ctx context.Context, id string) (*types.Profile, error) {
	c, err := s.b.Customers.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return toProfile(c), nil
}

// Wallet returns the customer's own balances and crypto deposit addresses.
func (s *Service) Wallet(ctx context.Context, id string) (*types.Wallet, error) {
	profile := busha.WithProfileID(id)
	bals, err := s.b.Balances.List(ctx, profile)
	if err != nil {
		return nil, err
	}
	w := &types.Wallet{Balances: []types.BalanceLine{}, DepositAddresses: []types.DepositAddress{}}
	held := map[string]bool{}
	if bals != nil {
		for _, b := range *bals {
			w.Balances = append(w.Balances, toBalance(b))
			held[b.Currency] = true
		}
	}
	for _, code := range cryptoCodes {
		if !held[code] {
			continue
		}
		if addr, err := s.b.Addresses.Get(ctx, code, profile); err == nil && addr != nil && addr.Address != "" {
			w.DepositAddresses = append(w.DepositAddresses, types.DepositAddress{
				Currency: code,
				Network:  addr.NetworkName,
				Address:  addr.Address,
				QRData:   addr.QRData,
			})
		}
	}
	return w, nil
}

// Accounts returns the customer's balances as a list of sub-accounts.
func (s *Service) Accounts(ctx context.Context, id string) ([]types.BalanceLine, error) {
	bals, err := s.b.Balances.List(ctx, busha.WithProfileID(id))
	if err != nil {
		return nil, err
	}
	lines := []types.BalanceLine{}
	if bals != nil {
		for _, b := range *bals {
			lines = append(lines, toBalance(b))
		}
	}
	return lines, nil
}

func (s *Service) Transactions(ctx context.Context, id string) ([]types.LedgerEntry, error) {
	txns, err := s.b.Transactions.List(ctx, busha.ListOptions{Limit: 25, Sort: busha.SortOrderDesc}, busha.WithProfileID(id))
	if err != nil {
		return nil, err
	}
	entries := []types.LedgerEntry{}
	if txns != nil {
		for _, t := range *txns {
			dir := "debit"
			if t.IsCredit {
				dir = "credit"
			}
			entries = append(entries, types.LedgerEntry{
				ID:          t.ID,
				Type:        string(t.Type),
				Status:      string(t.Status),
				Amount:      t.Amount,
				Currency:    t.Currency,
				Direction:   dir,
				Description: t.Description,
				Detail:      t.SubDescription,
				CreatedAt:   t.CreatedAt,
			})
		}
	}
	return entries, nil
}

func (s *Service) Rate(ctx context.Context, base, counter string) (*types.Rate, error) {
	base, counter = strings.ToUpper(base), strings.ToUpper(counter)
	pairs, err := s.b.Pairs.List(ctx, busha.ListPairsOptions{Base: base, Counter: counter})
	if err != nil {
		return nil, err
	}
	if pairs == nil || len(*pairs) == 0 {
		return nil, busha.ErrNoPairFound
	}
	p := (*pairs)[0]
	r := &types.Rate{Pair: p.ID, Base: p.Base, Counter: p.Counter}
	if p.BuyPrice != nil {
		r.BuyPrice = p.BuyPrice.Amount
	}
	if p.SellPrice != nil {
		r.SellPrice = p.SellPrice.Amount
	}
	return r, nil
}

// Preview quotes a conversion for display (unauthenticated — no funds moved).
func (s *Service) Preview(ctx context.Context, in types.PreviewRequest) (*types.Preview, error) {
	if err := validateConvert(in.SourceCurrency, in.TargetCurrency, in.SourceAmount); err != nil {
		return nil, err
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

// Convert moves the customer's own money from one currency to another, on their
// behalf. The quote and transfer both carry the customer's profile id.
func (s *Service) Convert(ctx context.Context, id string, in types.PreviewRequest) (*types.Convert, error) {
	if err := validateConvert(in.SourceCurrency, in.TargetCurrency, in.SourceAmount); err != nil {
		return nil, err
	}
	profile := busha.WithProfileID(id)
	q, err := s.b.Quotes.Create(ctx, busha.QuoteInput{
		SourceCurrency: strings.ToUpper(in.SourceCurrency),
		TargetCurrency: strings.ToUpper(in.TargetCurrency),
		SourceAmount:   in.SourceAmount,
		ReversalPolicy: "conversion_only",
	}, profile)
	if err != nil {
		return nil, err
	}
	t, err := s.b.Transfers.Create(ctx, busha.TransferInput{QuoteID: q.ID}, profile)
	if err != nil {
		return nil, err
	}
	return &types.Convert{QuoteID: q.ID, TransferID: t.ID, Status: string(t.Status)}, nil
}

func (s *Service) findByEmail(ctx context.Context, email string) *busha.Customer {
	custs, err := s.b.Customers.List(ctx, busha.ListOptions{Limit: 50, Sort: busha.SortOrderDesc})
	if err != nil || custs == nil {
		return nil
	}
	for i := range *custs {
		if strings.EqualFold((*custs)[i].Email, email) {
			return &(*custs)[i]
		}
	}
	return nil
}

func validateConvert(src, tgt, amount string) error {
	if src == "" || tgt == "" {
		return ErrCurrencyRequired
	}
	if strings.EqualFold(src, tgt) {
		return ErrSameCurrency
	}
	if amount == "" {
		return ErrAmountRequired
	}
	return nil
}

func toProfile(c *busha.Customer) *types.Profile {
	return &types.Profile{
		ID:     c.ID,
		Name:   displayName(c),
		Email:  c.Email,
		Type:   string(c.Type),
		Status: string(c.Status),
	}
}

func toBalance(b busha.Balance) types.BalanceLine {
	line := types.BalanceLine{Currency: b.Currency, Amount: "0"}
	if b.Available != nil {
		line.Amount = b.Available.Amount
		if b.Available.Fiat != nil {
			line.FiatAmount = b.Available.Fiat.Amount
		}
	}
	return line
}

func toPreview(q *busha.Quote) *types.Preview {
	p := &types.Preview{
		SourceCurrency: q.SourceCurrency,
		TargetCurrency: q.TargetCurrency,
		SourceAmount:   q.SourceAmount,
		TargetAmount:   q.TargetAmount,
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

func displayName(c *busha.Customer) string {
	if c.BusinessName != "" {
		return c.BusinessName
	}
	name := strings.TrimSpace(c.FirstName + " " + c.LastName)
	if name != "" {
		return name
	}
	return c.Email
}

func splitName(first, last, email string) (string, string) {
	first = strings.TrimSpace(first)
	last = strings.TrimSpace(last)
	if first == "" {
		first = strings.Split(email, "@")[0]
	}
	if last == "" {
		last = "Customer"
	}
	return first, last
}
