package platformfile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"GList/internal/domain/platform"
)

const schemaVersion = 1

type fileState struct {
	SchemaVersion int                              `json:"schema_version"`
	Products      []platform.Product               `json:"products"`
	Orders        []platform.Order                 `json:"orders"`
	Executions    []platform.Execution             `json:"executions"`
	Webhooks      []platform.WebhookReceipt        `json:"webhooks"`
	PaymentEvents map[string]platform.PaymentEvent `json:"payment_events"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data fileState
}

func New(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("platform store path: %w", platform.ErrInvalidInput)
	}
	s := &Store{path: path}
	storeFS := os.DirFS(filepath.Dir(path))
	b, err := fs.ReadFile(storeFS, filepath.Base(path))
	if errors.Is(err, os.ErrNotExist) {
		s.data = fileState{SchemaVersion: schemaVersion, PaymentEvents: map[string]platform.PaymentEvent{}}
		s.data.Products = demoProducts()
		if persistErr := s.persistLocked(); persistErr != nil {
			return nil, fmt.Errorf("seed platform store: %w", persistErr)
		}
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read platform store: %w", err)
	}
	if err := json.Unmarshal(b, &s.data); err != nil {
		return nil, fmt.Errorf("decode platform store: %w", err)
	}
	if s.data.SchemaVersion != schemaVersion {
		return nil, fmt.Errorf("platform store schema %d: %w", s.data.SchemaVersion, platform.ErrInvalidInput)
	}
	if s.data.PaymentEvents == nil {
		s.data.PaymentEvents = map[string]platform.PaymentEvent{}
	}
	return s, nil
}

func (s *Store) ReserveCheckout(ctx context.Context, id string) (platform.CheckoutIntent, error) {
	if err := contextErr(ctx); err != nil {
		return platform.CheckoutIntent{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return platform.CheckoutIntent{}, err
	}
	for i := range s.data.Orders {
		o := &s.data.Orders[i]
		if o.ID != id {
			continue
		}
		updated, intent, err := o.ReserveCheckout()
		if err != nil {
			return platform.CheckoutIntent{}, err
		}
		intentChanged := o.IntentID != updated.IntentID
		if !intentChanged {
			return intent, nil
		}
		previous := cloneState(s.data)
		*o = updated
		if err := s.persistLocked(); err != nil {
			s.data = previous
			return platform.CheckoutIntent{}, err
		}
		return intent, nil
	}
	return platform.CheckoutIntent{}, platform.ErrNotFound
}

func (s *Store) AttachCheckout(ctx context.Context, id string, session platform.CheckoutSession) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return err
	}
	for i := range s.data.Orders {
		if s.data.Orders[i].ID == id {
			updated, err := s.data.Orders[i].AttachCheckout(session)
			if err != nil {
				return err
			}
			previous := cloneState(s.data)
			s.data.Orders[i] = updated
			for _, event := range s.data.PaymentEvents {
				if event.OrderID != id || event.Status != statusPaid {
					continue
				}
				if paid, _, applyErr := s.data.Orders[i].ApplyPayment(event); applyErr == nil {
					s.data.Orders[i] = paid
					break
				}
			}
			if err := s.persistLocked(); err != nil {
				s.data = previous
				return err
			}
			return nil
		}
	}
	return platform.ErrNotFound
}

func (s *Store) PayDemoOrder(ctx context.Context, id string) (platform.Order, error) {
	if err := contextErr(ctx); err != nil {
		return platform.Order{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return platform.Order{}, err
	}
	for i := range s.data.Orders {
		if s.data.Orders[i].ID == id {
			updated, err := s.data.Orders[i].PayDemo()
			if err != nil {
				return platform.Order{}, err
			}
			statusChanged := s.data.Orders[i].Status != updated.Status
			if !statusChanged {
				return cloneOrder(s.data.Orders[i]), nil
			}
			previous := cloneState(s.data)
			s.data.Orders[i] = updated
			if err := s.persistLocked(); err != nil {
				s.data = previous
				return platform.Order{}, err
			}
			return cloneOrder(s.data.Orders[i]), nil
		}
	}
	return platform.Order{}, platform.ErrNotFound
}

func (s *Store) ApplyPayment(ctx context.Context, event platform.PaymentEvent) (bool, error) {
	if err := contextErr(ctx); err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return false, err
	}
	if err := event.Validate(); err != nil {
		return false, err
	}
	if _, ok := s.data.PaymentEvents[event.ID]; ok {
		return false, nil
	}
	idx := -1
	for i := range s.data.Orders {
		if s.data.Orders[i].ID == event.OrderID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false, platform.ErrNotFound
	}
	o := &s.data.Orders[idx]
	updated, restoreStock, err := o.ApplyPayment(event)
	if err != nil {
		return false, err
	}
	previous := cloneState(s.data)
	*o = updated
	s.data.PaymentEvents[event.ID] = event
	if restoreStock {
		for _, line := range o.Lines {
			for j := range s.data.Products {
				if s.data.Products[j].ID == line.ProductID {
					s.data.Products[j].Stock += line.Quantity
					break
				}
			}
		}
	}
	s.data.Webhooks = append(s.data.Webhooks, platform.WebhookReceipt{ID: event.ID, Type: event.Type, OrderID: event.OrderID, Status: event.Status, ReceivedAt: time.Now().UTC()})
	if err := s.persistLocked(); err != nil {
		s.data = previous
		return false, err
	}
	return true, nil
}
