package repo

import (
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
)

type GameSort string

const (
	GameSortID          GameSort = ""
	GameSortRatingDesc  GameSort = "rating_desc"
	GameSortUpdatedDesc GameSort = "updated_desc"
)

type GameQuery struct {
	Text      string
	Genres    []string
	MinPrice  *float64
	MaxPrice  *float64
	OnSale    *bool
	Developer string
	Publisher string
	Sort      GameSort
	Limit     int
	Offset    int
}

type GamePage struct {
	Games []*gameAgg.GameAgg
	Total int64
}

type GameMutation func(current *gameAgg.GameAgg) (*gameAgg.GameAgg, error)

type GameMutationResult struct {
	Game   *gameAgg.GameAgg
	Events []gameAgg.DomainEvent
}

type GameStore interface {
	GameRepository
	Query(ctx context.Context, query GameQuery) (GamePage, error)
	Mutate(ctx context.Context, id string, change GameMutation) (GameMutationResult, error)
}
