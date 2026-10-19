package platformfile

import (
	"GList/internal/domain/platform"
	"context"
)

func (s *Store) ExpireOrder(ctx context.Context, id string) (platform.Order, error) {
	if err := contextErr(ctx); err != nil {
		return platform.Order{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return platform.Order{}, err
	}
	for i := range s.data.Orders {
		o := &s.data.Orders[i]
		if o.ID != id {
			continue
		}
		updated, restoreStock, err := o.Cancel()
		if err != nil {
			return platform.Order{}, err
		}
		if !restoreStock {
			return cloneOrder(*o), nil
		}
		previous := cloneState(s.data)
		*o = updated
		for _, line := range o.Lines {
			for j := range s.data.Products {
				if s.data.Products[j].ID == line.ProductID {
					s.data.Products[j].Stock += line.Quantity
					break
				}
			}
		}
		if err := s.persistLocked(); err != nil {
			s.data = previous
			return platform.Order{}, err
		}
		return cloneOrder(*o), nil
	}
	return platform.Order{}, platform.ErrNotFound
}
