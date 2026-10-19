package persistence

import (
	"GList/internal/domain/repo"
	"context"
	"fmt"
	"sync"

	gameAgg "GList/internal/domain/aggregate/game"

	pkgErrors "GList/pkg/errors"
)

type MemoryGameRepository struct {
	data map[string]*gameAgg.GameAgg
	mu   sync.RWMutex
}

var _ repo.GameStore = (*MemoryGameRepository)(nil)

func NewMemoryGameRepository() *MemoryGameRepository {
	return &MemoryGameRepository{data: make(map[string]*gameAgg.GameAgg)}
}

func (r *MemoryGameRepository) FindByID(ctx context.Context, id string) (*gameAgg.GameAgg, error) {
	if err := validContext(ctx); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.data[id].Snapshot(), nil
}

func (r *MemoryGameRepository) FindByIDs(ctx context.Context, ids []string) ([]*gameAgg.GameAgg, error) {
	if err := validContext(ctx); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	games := make([]*gameAgg.GameAgg, 0, len(ids))
	for _, id := range ids {
		if game := r.data[id]; game != nil {
			games = append(games, game.Snapshot())
		}
	}
	return games, nil
}

func (r *MemoryGameRepository) Save(ctx context.Context, game *gameAgg.GameAgg) error {
	if err := validContext(ctx); err != nil {
		return err
	}
	if game == nil {
		return pkgErrors.ErrInvalidInput
	}
	if game.ID() == "" {
		return pkgErrors.ErrInvalidGameID
	}
	copy := game.Snapshot()
	copy.PullEvents()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	r.data[copy.ID()] = copy
	return nil
}

func (r *MemoryGameRepository) SaveAll(ctx context.Context, games []*gameAgg.GameAgg) error {
	if err := validContext(ctx); err != nil {
		return err
	}
	copies := make([]*gameAgg.GameAgg, 0, len(games))
	for _, game := range games {
		if game == nil {
			continue
		}
		if game.ID() == "" {
			return pkgErrors.ErrInvalidGameID
		}
		copy := game.Snapshot()
		copy.PullEvents()
		copies = append(copies, copy)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, game := range copies {
		r.data[game.ID()] = game
	}
	return nil
}

func (r *MemoryGameRepository) Delete(ctx context.Context, id string) error {
	if err := validContext(ctx); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	delete(r.data, id)
	return nil
}

func (r *MemoryGameRepository) Exists(ctx context.Context, id string) (bool, error) {
	if err := validContext(ctx); err != nil {
		return false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	_, ok := r.data[id]
	return ok, nil
}

func (r *MemoryGameRepository) Mutate(ctx context.Context, id string, change repo.GameMutation) (repo.GameMutationResult, error) {
	if err := validContext(ctx); err != nil {
		return repo.GameMutationResult{}, err
	}
	if id == "" {
		return repo.GameMutationResult{}, pkgErrors.ErrInvalidGameID
	}
	if change == nil {
		return repo.GameMutationResult{}, pkgErrors.ErrInvalidInput
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return repo.GameMutationResult{}, err
	}
	current := r.data[id].Snapshot()
	if current != nil {
		current.PullEvents()
	}
	changed, err := change(current)
	if err != nil {
		return repo.GameMutationResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return repo.GameMutationResult{}, err
	}
	if changed != nil && changed.ID() != id {
		return repo.GameMutationResult{}, fmt.Errorf("game mutation returned id %q for key %q: %w", changed.ID(), id, pkgErrors.ErrInvalidGameID)
	}
	var events []gameAgg.DomainEvent
	if changed != nil {
		stored := changed.Snapshot()
		events = stored.PullEvents()
		r.data[id] = stored
		return repo.GameMutationResult{Game: stored.Snapshot(), Events: events}, nil
	}
	delete(r.data, id)
	return repo.GameMutationResult{Events: events}, nil
}

func validContext(ctx context.Context) error {
	if ctx == nil {
		return pkgErrors.ErrInvalidInput
	}
	return ctx.Err()
}
