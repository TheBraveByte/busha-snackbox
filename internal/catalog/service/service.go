package service

import (
	"errors"

	"github.com/iamyak/snackbox/internal/catalog/types"
)

var ErrNotFound = errors.New("catalog: item not found")

type Service struct {
	items []types.Item
	byID  map[string]types.Item
}

func NewService(items []types.Item) *Service {
	idx := make(map[string]types.Item, len(items))
	for _, it := range items {
		idx[it.ID] = it
	}
	return &Service{items: items, byID: idx}
}

func (s *Service) List() []types.Item { return s.items }

func (s *Service) Get(id string) (types.Item, error) {
	it, ok := s.byID[id]
	if !ok {
		return types.Item{}, ErrNotFound
	}
	return it, nil
}
