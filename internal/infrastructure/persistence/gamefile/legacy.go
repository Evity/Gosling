package gamefile

import (
	"context"
	"fmt"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
	memory "GList/internal/infrastructure/persistence/memory"
	pkgErrors "GList/pkg/errors"
)

func (s *Store) FindByID(ctx context.Context, id string) (*gameAgg.GameAgg, error) {
	if err := validContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrStoreClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	record, ok := s.state.LegacyGames[id]
	if !ok {
		return nil, nil
	}
	return gameAgg.RestoreGame(record)
}

func (s *Store) FindByIDs(ctx context.Context, ids []string) ([]*gameAgg.GameAgg, error) {
	if err := validContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrStoreClosed
	}
	games := make([]*gameAgg.GameAgg, 0, len(ids))
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if record, ok := s.state.LegacyGames[id]; ok {
			game, err := gameAgg.RestoreGame(record)
			if err != nil {
				return nil, fmt.Errorf("restore legacy game %q: %w", id, err)
			}
			games = append(games, game)
		}
	}
	return games, nil
}

func (s *Store) Search(ctx context.Context, query string, limit, offset int) ([]*gameAgg.GameAgg, int64, error) {
	page, err := s.Query(ctx, repo.GameQuery{Text: query, Limit: limit, Offset: offset})
	return page.Games, page.Total, err
}

func (s *Store) Save(ctx context.Context, aggregate *gameAgg.GameAgg) error {
	if aggregate == nil {
		return pkgErrors.ErrInvalidInput
	}
	if aggregate.ID() == "" {
		return pkgErrors.ErrInvalidGameID
	}
	_, err := s.commit(ctx, func(next *diskState) error {
		next.LegacyGames[aggregate.ID()] = aggregate.ToRecord()
		return nil
	})
	return err
}

func (s *Store) SaveAll(ctx context.Context, aggregates []*gameAgg.GameAgg) error {
	records := make([]gameAgg.GameRecord, 0, len(aggregates))
	for _, aggregate := range aggregates {
		if aggregate == nil {
			continue
		}
		if aggregate.ID() == "" {
			return pkgErrors.ErrInvalidGameID
		}
		records = append(records, aggregate.ToRecord())
	}
	_, err := s.commit(ctx, func(next *diskState) error {
		for _, record := range records {
			next.LegacyGames[record.ID] = record
		}
		return nil
	})
	return err
}

func (s *Store) Delete(ctx context.Context, id string) error {
	_, err := s.commit(ctx, func(next *diskState) error {
		delete(next.LegacyGames, id)
		return nil
	})
	return err
}

func (s *Store) Exists(ctx context.Context, id string) (bool, error) {
	if err := validContext(ctx); err != nil {
		return false, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return false, ErrStoreClosed
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	_, exists := s.state.LegacyGames[id]
	return exists, nil
}

func (s *Store) Mutate(ctx context.Context, id string, change repo.GameMutation) (repo.GameMutationResult, error) {
	if id == "" {
		return repo.GameMutationResult{}, pkgErrors.ErrInvalidGameID
	}
	if change == nil {
		return repo.GameMutationResult{}, pkgErrors.ErrInvalidInput
	}
	var result repo.GameMutationResult
	_, err := s.commit(ctx, func(next *diskState) error {
		var current *gameAgg.GameAgg
		if record, exists := next.LegacyGames[id]; exists {
			restored, restoreErr := gameAgg.RestoreGame(record)
			if restoreErr != nil {
				return fmt.Errorf("restore legacy game %q: %w", id, restoreErr)
			}
			current = restored
		}
		changed, changeErr := change(current)
		if changeErr != nil {
			return changeErr
		}
		if changed != nil && changed.ID() != id {
			return fmt.Errorf("game mutation returned id %q for key %q: %w", changed.ID(), id, pkgErrors.ErrInvalidGameID)
		}
		if changed == nil {
			delete(next.LegacyGames, id)
			return nil
		}
		stored := changed.ToRecord()
		resultGame, restoreErr := gameAgg.RestoreGame(stored)
		if restoreErr != nil {
			return fmt.Errorf("validate changed game %q: %w", id, restoreErr)
		}
		result = repo.GameMutationResult{Game: resultGame, Events: changed.PullEvents()}
		next.LegacyGames[id] = stored
		return nil
	})
	if err != nil {
		return repo.GameMutationResult{}, err
	}
	return result, nil
}

func (s *Store) Query(ctx context.Context, query repo.GameQuery) (repo.GamePage, error) {
	if err := validContext(ctx); err != nil {
		return repo.GamePage{}, err
	}
	s.mu.RLock()
	if s.closed {
		s.mu.RUnlock()
		return repo.GamePage{}, ErrStoreClosed
	}
	records := make([]gameAgg.GameRecord, 0, len(s.state.LegacyGames))
	for _, record := range s.state.LegacyGames {
		records = append(records, record)
	}
	s.mu.RUnlock()
	games := make([]*gameAgg.GameAgg, 0, len(records))
	for _, record := range records {
		if err := ctx.Err(); err != nil {
			return repo.GamePage{}, err
		}
		game, err := gameAgg.RestoreGame(record)
		if err != nil {
			return repo.GamePage{}, fmt.Errorf("restore legacy game %q: %w", record.ID, err)
		}
		games = append(games, game)
	}
	memoryStore := memory.NewMemoryGameRepository()
	if err := memoryStore.SaveAll(ctx, games); err != nil {
		return repo.GamePage{}, err
	}
	return memoryStore.Query(ctx, query)
}

func validContext(ctx context.Context) error {
	if ctx == nil {
		return pkgErrors.ErrInvalidInput
	}
	return ctx.Err()
}
