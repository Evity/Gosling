package platformfile

import (
	"GList/internal/domain/platform"
	"context"
	"time"
)

func (s *Store) Orders(ctx context.Context) ([]platform.Order, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneOrders(s.data.Orders), nil
}
func (s *Store) CreateOrder(ctx context.Context, order platform.Order) (platform.Order, error) {
	if err := contextErr(ctx); err != nil {
		return platform.Order{}, err
	}
	if order.ID == "" || len(order.Lines) == 0 || order.AmountMinor < 0 || (order.Status != "" && order.Status != statusPending) {
		return platform.Order{}, platform.ErrInvalidInput
	}
	for _, line := range order.Lines {
		if line.ProductID == "" || line.Quantity < 1 || line.Quantity > 100 || line.UnitAmountMinor < 0 {
			return platform.Order{}, platform.ErrInvalidInput
		}
	}
	if order.Mode != platform.Demo && order.Mode != platform.Live {
		return platform.Order{}, platform.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return platform.Order{}, err
	}
	previous := cloneState(s.data)
	for _, existing := range s.data.Orders {
		if existing.ID == order.ID {
			return cloneOrder(existing), platform.ErrConflict
		}
	}
	for _, line := range order.Lines {
		found := false
		for i := range s.data.Products {
			if s.data.Products[i].ID == line.ProductID {
				found = true
				if s.data.Products[i].Stock < line.Quantity {
					s.data = previous
					return platform.Order{}, platform.ErrConflict
				}
				s.data.Products[i].Stock -= line.Quantity
				break
			}
		}
		if !found {
			s.data = previous
			return platform.Order{}, platform.ErrNotFound
		}
	}
	if order.Status == "" {
		order.Status = statusPending
	}
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Now().UTC()
	}
	s.data.Orders = append(s.data.Orders, cloneOrder(order))
	if err := s.persistLocked(); err != nil {
		s.data = previous
		return platform.Order{}, err
	}
	return cloneOrder(order), nil
}
func (s *Store) GetOrder(ctx context.Context, id string) (platform.Order, error) {
	if err := contextErr(ctx); err != nil {
		return platform.Order{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, o := range s.data.Orders {
		if o.ID == id {
			return cloneOrder(o), nil
		}
	}
	return platform.Order{}, platform.ErrNotFound
}
