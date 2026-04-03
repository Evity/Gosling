package persistence

import (
	"context"
	"fmt"
	"sync"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
)

// MemoryGameRepository 内存游戏仓储实现（用于开发/测试）
type MemoryGameRepository struct {
	data map[string]*gameAgg.GameAgg
	mu   sync.RWMutex
}

// NewMemoryGameRepository 创建内存游戏仓储
func NewMemoryGameRepository() repo.GameRepository {
	return &MemoryGameRepository{
		data: make(map[string]*gameAgg.GameAgg),
	}
}

func (r *MemoryGameRepository) FindByID(ctx context.Context, id string) (*gameAgg.GameAgg, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	game, ok := r.data[id]
	if !ok {
		return nil, nil
	}
	return game, nil
}

func (r *MemoryGameRepository) FindByIDs(ctx context.Context, ids []string) ([]*gameAgg.GameAgg, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	games := make([]*gameAgg.GameAgg, 0, len(ids))
	for _, id := range ids {
		if game, ok := r.data[id]; ok {
			games = append(games, game)
		}
	}
	return games, nil
}

func (r *MemoryGameRepository) Search(ctx context.Context, query string, limit, offset int) ([]*gameAgg.GameAgg, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var results []*gameAgg.GameAgg
	for _, game := range r.data {
		// 简单的名称匹配
		if query == "" || containsIgnoreCase(game.Name(), query) {
			results = append(results, game)
		}
	}

	total := int64(len(results))

	// 分页
	if offset >= len(results) {
		return []*gameAgg.GameAgg{}, total, nil
	}

	end := offset + limit
	if end > len(results) {
		end = len(results)
	}

	return results[offset:end], total, nil
}

func (r *MemoryGameRepository) Save(ctx context.Context, game *gameAgg.GameAgg) error {
	if game == nil {
		return fmt.Errorf("game cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[game.ID()] = game
	return nil
}

func (r *MemoryGameRepository) SaveAll(ctx context.Context, games []*gameAgg.GameAgg) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, game := range games {
		if game != nil {
			r.data[game.ID()] = game
		}
	}
	return nil
}

func (r *MemoryGameRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.data, id)
	return nil
}

func (r *MemoryGameRepository) Exists(ctx context.Context, id string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.data[id]
	return ok, nil
}

// containsIgnoreCase 简单的字符串包含检查
func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && contains(toLower(s), toLower(substr))))
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}

// MemoryGameQueryRepository 内存游戏查询仓储
type MemoryGameQueryRepository struct {
	repo repo.GameRepository
}

// NewMemoryGameQueryRepository 创建内存游戏查询仓储
func NewMemoryGameQueryRepository(gameRepo repo.GameRepository) repo.GameQueryRepository {
	return &MemoryGameQueryRepository{repo: gameRepo}
}

func (r *MemoryGameQueryRepository) FindByDeveloper(ctx context.Context, developer string, limit, offset int) ([]*gameAgg.GameAgg, error) {
	games, _, err := r.repo.Search(ctx, "", 1000, 0)
	if err != nil {
		return nil, err
	}

	var results []*gameAgg.GameAgg
	for _, game := range games {
		if game.Developer() == developer {
			results = append(results, game)
		}
	}

	if offset >= len(results) {
		return []*gameAgg.GameAgg{}, nil
	}
	end := offset + limit
	if end > len(results) {
		end = len(results)
	}
	return results[offset:end], nil
}

func (r *MemoryGameQueryRepository) FindByPublisher(ctx context.Context, publisher string, limit, offset int) ([]*gameAgg.GameAgg, error) {
	games, _, err := r.repo.Search(ctx, "", 1000, 0)
	if err != nil {
		return nil, err
	}

	var results []*gameAgg.GameAgg
	for _, game := range games {
		if game.Publisher() == publisher {
			results = append(results, game)
		}
	}

	if offset >= len(results) {
		return []*gameAgg.GameAgg{}, nil
	}
	end := offset + limit
	if end > len(results) {
		end = len(results)
	}
	return results[offset:end], nil
}

func (r *MemoryGameQueryRepository) FindByGenre(ctx context.Context, genre string, limit, offset int) ([]*gameAgg.GameAgg, error) {
	games, _, err := r.repo.Search(ctx, "", 1000, 0)
	if err != nil {
		return nil, err
	}

	var results []*gameAgg.GameAgg
	for _, game := range games {
		for _, g := range game.Genres() {
			if g == genre {
				results = append(results, game)
				break
			}
		}
	}

	if offset >= len(results) {
		return []*gameAgg.GameAgg{}, nil
	}
	end := offset + limit
	if end > len(results) {
		end = len(results)
	}
	return results[offset:end], nil
}

func (r *MemoryGameQueryRepository) FindByPriceRange(ctx context.Context, minPrice, maxPrice float64, limit, offset int) ([]*gameAgg.GameAgg, error) {
	games, _, err := r.repo.Search(ctx, "", 1000, 0)
	if err != nil {
		return nil, err
	}

	var results []*gameAgg.GameAgg
	for _, game := range games {
		price := game.CurrentPrice().GetPrice()
		if price >= minPrice && price <= maxPrice {
			results = append(results, game)
		}
	}

	if offset >= len(results) {
		return []*gameAgg.GameAgg{}, nil
	}
	end := offset + limit
	if end > len(results) {
		end = len(results)
	}
	return results[offset:end], nil
}

func (r *MemoryGameQueryRepository) FindOnSale(ctx context.Context, limit, offset int) ([]*gameAgg.GameAgg, error) {
	games, _, err := r.repo.Search(ctx, "", 1000, 0)
	if err != nil {
		return nil, err
	}

	var results []*gameAgg.GameAgg
	for _, game := range games {
		if game.IsOnSale() {
			results = append(results, game)
		}
	}

	if offset >= len(results) {
		return []*gameAgg.GameAgg{}, nil
	}
	end := offset + limit
	if end > len(results) {
		end = len(results)
	}
	return results[offset:end], nil
}

func (r *MemoryGameQueryRepository) FindTopRated(ctx context.Context, limit int) ([]*gameAgg.GameAgg, error) {
	games, _, err := r.repo.Search(ctx, "", 1000, 0)
	if err != nil {
		return nil, err
	}

	// 简单排序（按 Metacritic 分数）
	for i := 0; i < len(games)-1; i++ {
		for j := i + 1; j < len(games); j++ {
			if games[j].MetacriticScore() > games[i].MetacriticScore() {
				games[i], games[j] = games[j], games[i]
			}
		}
	}

	if limit > len(games) {
		limit = len(games)
	}
	return games[:limit], nil
}

func (r *MemoryGameQueryRepository) FindRecentlyUpdated(ctx context.Context, limit int) ([]*gameAgg.GameAgg, error) {
	games, _, err := r.repo.Search(ctx, "", 1000, 0)
	if err != nil {
		return nil, err
	}

	// 按更新时间排序
	for i := 0; i < len(games)-1; i++ {
		for j := i + 1; j < len(games); j++ {
			if games[j].UpdatedAt().After(games[i].UpdatedAt()) {
				games[i], games[j] = games[j], games[i]
			}
		}
	}

	if limit > len(games) {
		limit = len(games)
	}
	return games[:limit], nil
}
