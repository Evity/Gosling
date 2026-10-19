package repo

import (
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
)

type CatalogMutation func(*gameAgg.CatalogState) error

type CatalogStore interface {
	Snapshot(ctx context.Context) (gameAgg.CatalogState, error)
	Transact(ctx context.Context, change CatalogMutation) (gameAgg.CatalogState, error)
}
