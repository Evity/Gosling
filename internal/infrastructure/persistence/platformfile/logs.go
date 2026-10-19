package platformfile

import (
	"GList/internal/domain/platform"
	"context"
)

func (s *Store) Executions(ctx context.Context) ([]platform.Execution, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneExecutions(s.data.Executions), nil
}
func (s *Store) SaveExecution(ctx context.Context, e platform.Execution) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := contextErr(ctx); err != nil {
		return err
	}
	previous := cloneState(s.data)
	s.data.Executions = append(s.data.Executions, cloneExecution(e))
	if len(s.data.Executions) > 300 {
		s.data.Executions = s.data.Executions[len(s.data.Executions)-300:]
	}
	if err := s.persistLocked(); err != nil {
		s.data = previous
		return err
	}
	return nil
}
func (s *Store) Webhooks(ctx context.Context) ([]platform.WebhookReceipt, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]platform.WebhookReceipt{}, s.data.Webhooks...), nil
}
