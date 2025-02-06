package application

import (
	"GList/internal/game/domain"
	"GList/pkg/steamapi"
	"context"
	"time"
)

type GameService struct {
	repo     domain.GameRepository
	steamAPI steamapi.Client
	cache    domain.Cache
}

func NewGameService(
	repo domain.GameRepository,
	steamAPI steamapi.Client,
	cache domain.Cache,
) *GameService {
	return &GameService{
		repo:     repo,
		steamAPI: steamAPI,
		cache:    cache,
	}
}

// 用例：获取游戏详情（带缓存）
func (s *GameService) GetGameDetails(ctx context.Context, gameID string) (*domain.Game, error) {
	// 1. 检查缓存
	if cached, err := s.cache.Get(ctx, "game:"+gameID); err == nil {
		return cached.(*domain.Game), nil
	}

	// 2. 查询仓储
	game, err := s.repo.FindByID(gameID)
	if err != nil {
		return nil, err
	}

	// 3. 更新外部数据
	if needsUpdate(game) {
		updatedGame, err := s.steamAPI.FetchGameDetails(gameID)
		if err != nil {
			return nil, err
		}
		game = mergeData(game, updatedGame)
		_ = s.repo.Save(game)
	}

	// 4. 设置缓存
	_ = s.cache.Set(ctx, "game:"+gameID, game, 1*time.Hour)

	return game, nil
}
