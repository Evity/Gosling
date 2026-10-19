package platformfile

import (
	"GList/internal/domain/platform"
	"context"
)

func (s *Store) Products(ctx context.Context) ([]platform.Product, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneProducts(s.data.Products), nil
}

func (s *Store) SaveProduct(ctx context.Context, p platform.Product) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	if p.ID == "" || p.Title == "" || p.AmountMinor < 0 || p.Stock < 0 {
		return platform.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return err
	}
	previous := cloneState(s.data)
	for i := range s.data.Products {
		if s.data.Products[i].ID == p.ID {
			s.data.Products[i] = p
			if err := s.persistLocked(); err != nil {
				s.data = previous
				return err
			}
			return nil
		}
	}
	s.data.Products = append(s.data.Products, p)
	if err := s.persistLocked(); err != nil {
		s.data = previous
		return err
	}
	return nil
}

func (s *Store) ImportProducts(ctx context.Context, products []platform.Product) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return err
	}
	previous := cloneState(s.data)
	for _, p := range products {
		if p.ID == "" || p.Title == "" || p.AmountMinor < 0 || p.Stock < 0 {
			s.data = previous
			return platform.ErrInvalidInput
		}
		found := false
		for i := range s.data.Products {
			if s.data.Products[i].ID == p.ID {
				s.data.Products[i] = p
				found = true
				break
			}
		}
		if !found {
			s.data.Products = append(s.data.Products, p)
		}
	}
	if err := s.persistLocked(); err != nil {
		s.data = previous
		return err
	}
	return nil
}
