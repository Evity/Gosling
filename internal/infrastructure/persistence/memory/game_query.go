package persistence

import (
	"GList/internal/domain/repo"
	"context"
	"sort"
	"strings"

	gameAgg "GList/internal/domain/aggregate/game"

	pkgErrors "GList/pkg/errors"
)

func (r *MemoryGameRepository) Query(ctx context.Context, query repo.GameQuery) (repo.GamePage, error) {
	if ctx == nil {
		return repo.GamePage{}, pkgErrors.ErrInvalidInput
	}
	if query.Limit < 0 || query.Offset < 0 {
		return repo.GamePage{}, pkgErrors.ErrInvalidInput
	}
	if query.Sort != repo.GameSortID && query.Sort != repo.GameSortRatingDesc && query.Sort != repo.GameSortUpdatedDesc {
		return repo.GamePage{}, pkgErrors.ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return repo.GamePage{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	games := make([]*gameAgg.GameAgg, 0, len(r.data))
	for _, game := range r.data {
		if err := ctx.Err(); err != nil {
			return repo.GamePage{}, err
		}
		if matchesGame(game, query) {
			games = append(games, game)
		}
	}
	if err := ctx.Err(); err != nil {
		return repo.GamePage{}, err
	}
	sort.Slice(games, func(i, j int) bool { return lessGame(games[i], games[j], query.Sort) })
	if err := ctx.Err(); err != nil {
		return repo.GamePage{}, err
	}

	total := int64(len(games))
	if query.Limit == 0 || query.Offset >= len(games) {
		return repo.GamePage{Games: []*gameAgg.GameAgg{}, Total: total}, nil
	}
	end := len(games)
	if query.Limit < end-query.Offset {
		end = query.Offset + query.Limit
	}
	page := make([]*gameAgg.GameAgg, 0, end-query.Offset)
	for _, game := range games[query.Offset:end] {
		if err := ctx.Err(); err != nil {
			return repo.GamePage{}, err
		}
		page = append(page, game.Snapshot())
	}
	return repo.GamePage{Games: page, Total: total}, nil
}

func (r *MemoryGameRepository) Search(ctx context.Context, query string, limit, offset int) ([]*gameAgg.GameAgg, int64, error) {
	page, err := r.Query(ctx, repo.GameQuery{Text: query, Limit: limit, Offset: offset})
	return page.Games, page.Total, err
}

func matchesGame(game *gameAgg.GameAgg, query repo.GameQuery) bool {
	if query.Text != "" && !strings.Contains(strings.ToLower(game.Name()), strings.ToLower(query.Text)) {
		return false
	}
	if query.Developer != "" && game.Developer() != query.Developer {
		return false
	}
	if query.Publisher != "" && game.Publisher() != query.Publisher {
		return false
	}
	if query.MinPrice != nil && game.CurrentPrice().GetPrice() < *query.MinPrice {
		return false
	}
	if query.MaxPrice != nil && game.CurrentPrice().GetPrice() > *query.MaxPrice {
		return false
	}
	if query.OnSale != nil && game.IsOnSale() != *query.OnSale {
		return false
	}
	if len(query.Genres) == 0 {
		return true
	}
	genres := game.Genres()
	for _, wanted := range query.Genres {
		for _, genre := range genres {
			if genre == wanted {
				return true
			}
		}
	}
	return false
}

func lessGame(left, right *gameAgg.GameAgg, sortBy repo.GameSort) bool {
	switch sortBy {
	case repo.GameSortID:
		return left.ID() < right.ID()
	case repo.GameSortRatingDesc:
		if left.MetacriticScore() != right.MetacriticScore() {
			return left.MetacriticScore() > right.MetacriticScore()
		}
	case repo.GameSortUpdatedDesc:
		if !left.UpdatedAt().Equal(right.UpdatedAt()) {
			return left.UpdatedAt().After(right.UpdatedAt())
		}
	}
	return left.ID() < right.ID()
}
