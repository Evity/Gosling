package persistence

import (
	"GList/internal/domain/repo"
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
)

type MemoryGameQueryRepository struct {
	store repo.GameStore
}

func NewMemoryGameQueryRepository(store repo.GameStore) repo.GameQueryRepository {
	return &MemoryGameQueryRepository{store: store}
}

func (r *MemoryGameQueryRepository) FindByDeveloper(ctx context.Context, developer string, limit, offset int) ([]*gameAgg.GameAgg, error) {
	return r.query(ctx, repo.GameQuery{Developer: developer, Limit: limit, Offset: offset})
}

func (r *MemoryGameQueryRepository) FindByPublisher(ctx context.Context, publisher string, limit, offset int) ([]*gameAgg.GameAgg, error) {
	return r.query(ctx, repo.GameQuery{Publisher: publisher, Limit: limit, Offset: offset})
}

func (r *MemoryGameQueryRepository) FindByGenre(ctx context.Context, genre string, limit, offset int) ([]*gameAgg.GameAgg, error) {
	return r.query(ctx, repo.GameQuery{Genres: []string{genre}, Limit: limit, Offset: offset})
}

func (r *MemoryGameQueryRepository) FindByPriceRange(ctx context.Context, minPrice, maxPrice float64, limit, offset int) ([]*gameAgg.GameAgg, error) {
	return r.query(ctx, repo.GameQuery{MinPrice: &minPrice, MaxPrice: &maxPrice, Limit: limit, Offset: offset})
}

func (r *MemoryGameQueryRepository) FindOnSale(ctx context.Context, limit, offset int) ([]*gameAgg.GameAgg, error) {
	onSale := true
	return r.query(ctx, repo.GameQuery{OnSale: &onSale, Limit: limit, Offset: offset})
}

func (r *MemoryGameQueryRepository) FindTopRated(ctx context.Context, limit int) ([]*gameAgg.GameAgg, error) {
	return r.query(ctx, repo.GameQuery{Sort: repo.GameSortRatingDesc, Limit: limit})
}

func (r *MemoryGameQueryRepository) FindRecentlyUpdated(ctx context.Context, limit int) ([]*gameAgg.GameAgg, error) {
	return r.query(ctx, repo.GameQuery{Sort: repo.GameSortUpdatedDesc, Limit: limit})
}

func (r *MemoryGameQueryRepository) query(ctx context.Context, query repo.GameQuery) ([]*gameAgg.GameAgg, error) {
	page, err := r.store.Query(ctx, query)
	return page.Games, err
}
