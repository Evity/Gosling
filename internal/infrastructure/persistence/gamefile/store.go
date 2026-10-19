package gamefile

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

const maxStoreSize = 64 << 20

var (
	ErrStoreLocked = errors.New("game catalog is already open by another process")
	ErrStoreClosed = errors.New("game catalog store is closed")
)

type diskState struct {
	SchemaVersion int                           `json:"schema_version"`
	Mode          gameAgg.CatalogMode           `json:"mode"`
	Revision      uint64                        `json:"revision"`
	Catalog       gameAgg.CatalogState          `json:"catalog"`
	LegacyGames   map[string]gameAgg.GameRecord `json:"legacy_games"`
}

type Store struct {
	mu     sync.RWMutex
	path   string
	mode   gameAgg.CatalogMode
	lock   io.Closer
	state  diskState
	closed bool
}

var (
	_ repo.CatalogStore = (*Store)(nil)
	_ repo.GameStore    = (*Store)(nil)
)

func New(directory string, mode gameAgg.CatalogMode) (*Store, error) {
	initialCatalog, err := gameAgg.NewCatalogState(mode)
	if err != nil {
		return nil, err
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return nil, fmt.Errorf("resolve game data directory: %w", err)
	}
	if err = os.MkdirAll(absolute, 0o700); err != nil {
		return nil, fmt.Errorf("create game data directory: %w", err)
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, fmt.Errorf("resolve game data directory symlinks: %w", err)
	}
	name := "game-catalog-" + string(mode)
	path := filepath.Join(canonical, name+".json")
	lock, err := acquireProcessLock(filepath.Join(canonical, name+".lock"))
	if err != nil {
		return nil, fmt.Errorf("lock %s catalog: %w", mode, err)
	}
	store := &Store{path: path, mode: mode, lock: lock}
	state, exists, err := readState(path, mode)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("load %s game catalog: %w", mode, err), lock.Close())
	}
	if !exists {
		state = diskState{SchemaVersion: gameAgg.CatalogSchemaVersion, Mode: mode, Catalog: initialCatalog, LegacyGames: map[string]gameAgg.GameRecord{}}
		if err = writeState(path, state); err != nil {
			return nil, errors.Join(fmt.Errorf("initialize %s game catalog: %w", mode, err), lock.Close())
		}
	}
	store.state = state
	return store, nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	return s.lock.Close()
}

func (s *Store) Snapshot(ctx context.Context) (gameAgg.CatalogState, error) {
	if ctx == nil {
		return gameAgg.CatalogState{}, errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return gameAgg.CatalogState{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return gameAgg.CatalogState{}, ErrStoreClosed
	}
	return s.state.Catalog.Clone(), nil
}

func (s *Store) Transact(ctx context.Context, change repo.CatalogMutation) (gameAgg.CatalogState, error) {
	if change == nil {
		return gameAgg.CatalogState{}, errors.New("catalog mutation is required")
	}
	state, err := s.commit(ctx, func(next *diskState) error {
		if err := change(&next.Catalog); err != nil {
			return err
		}
		next.Catalog.Revision++
		return next.Catalog.Validate()
	})
	if err != nil {
		return gameAgg.CatalogState{}, err
	}
	return state.Catalog.Clone(), nil
}

func (s *Store) commit(ctx context.Context, change func(*diskState) error) (diskState, error) {
	if ctx == nil {
		return diskState{}, errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return diskState{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return diskState{}, ErrStoreClosed
	}
	next := cloneDiskState(s.state)
	if err := change(&next); err != nil {
		return diskState{}, err
	}
	if err := ctx.Err(); err != nil {
		return diskState{}, err
	}
	next.Revision++
	if err := validateDiskState(next, s.mode); err != nil {
		return diskState{}, err
	}
	if err := writeState(s.path, next); err != nil {
		return diskState{}, fmt.Errorf("commit game catalog: %w", err)
	}
	s.state = next
	return cloneDiskState(next), nil
}

func cloneDiskState(state diskState) diskState {
	copy := state
	copy.Catalog = state.Catalog.Clone()
	copy.LegacyGames = make(map[string]gameAgg.GameRecord, len(state.LegacyGames))
	for id, record := range state.LegacyGames {
		record.Genres = append([]string(nil), record.Genres...)
		record.Tags = append([]string(nil), record.Tags...)
		record.Prices = append([]gameAgg.StoredPrice(nil), record.Prices...)
		if record.CurrentPrice != nil {
			current := *record.CurrentPrice
			record.CurrentPrice = &current
		}
		copy.LegacyGames[id] = record
	}
	return copy
}
