package service

import (
	"context"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/wallet/types"
)

type Service struct {
	b *busha.Client
}

func NewService(b *busha.Client) *Service { return &Service{b: b} }

func (s *Service) Snapshot(ctx context.Context) (*types.Snapshot, error) {
	bals, err := s.b.Balances.List(ctx)
	if err != nil {
		return nil, err
	}
	snap := &types.Snapshot{DepositAddresses: []types.DepositAddress{}}
	cryptoCodes := map[string]bool{}
	if bals != nil {
		for _, b := range *bals {
			amount := "0"
			if b.Available != nil {
				amount = b.Available.Amount
			}
			snap.Balances = append(snap.Balances, types.BalanceLine{Currency: b.Currency, Amount: amount})
			cryptoCodes[b.Currency] = true
		}
	}
	for _, code := range []string{"BTC", "USDT", "USDC", "ETH"} {
		if !cryptoCodes[code] {
			continue
		}
		if addr, err := s.b.Addresses.Get(ctx, code); err == nil && addr != nil && addr.Address != "" {
			snap.DepositAddresses = append(snap.DepositAddresses, types.DepositAddress{
				Currency:       code,
				Network:        addr.NetworkName,
				Address:        addr.Address,
				QRData:         addr.QRData,
				MinimumDeposit: addr.MinimumDeposit,
			})
		}
	}
	if vban, err := s.b.VBAN.Get(ctx, string(busha.CurrencyNGN)); err == nil && vban != nil && vban.AccountNumber != "" {
		snap.VirtualAccount = &types.VirtualAccount{
			Bank:          vban.BankName,
			AccountNumber: vban.AccountNumber,
			AccountName:   vban.AccountName,
		}
	}
	return snap, nil
}

func (s *Service) RegenerateAddress(ctx context.Context, currency string) (*busha.DepositAddress, error) {
	return s.b.Addresses.Regenerate(ctx, busha.RegenerateAddressInput{Currency: currency, Network: currency})
}
