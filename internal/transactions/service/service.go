package service

import (
	"context"

	"github.com/iamyak/snackbox/internal/busha"
	"github.com/iamyak/snackbox/internal/transactions/types"
)

type Service struct {
	b *busha.Client
}

func NewService(b *busha.Client) *Service { return &Service{b: b} }

// List returns the merchant's transaction ledger, newest first.
func (s *Service) List(ctx context.Context, limit int, cursor string) (*types.Ledger, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	txns, err := s.b.Transactions.List(ctx, busha.ListOptions{
		Limit:  limit,
		Cursor: cursor,
		Sort:   busha.SortOrderDesc,
	})
	if err != nil {
		return nil, err
	}
	ledger := &types.Ledger{Entries: []types.Entry{}}
	if txns != nil {
		for _, t := range *txns {
			ledger.Entries = append(ledger.Entries, toEntry(t))
		}
	}
	return ledger, nil
}

func toEntry(t busha.Transaction) types.Entry {
	dir := "debit"
	if t.IsCredit {
		dir = "credit"
	}
	return types.Entry{
		ID:          t.ID,
		Type:        string(t.Type),
		Status:      string(t.Status),
		Amount:      t.Amount,
		Currency:    t.Currency,
		Direction:   dir,
		Description: t.Description,
		Detail:      t.SubDescription,
		Reference:   t.Reference,
		CreatedAt:   t.CreatedAt,
	}
}
