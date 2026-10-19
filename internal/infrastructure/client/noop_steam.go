package client

import (
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
)

// NoopSteamClient 空操作 Steam 客户端（用于开发/测试）
type NoopSteamClient struct{}

// NewNoopSteamClient 创建空操作 Steam 客户端
func NewNoopSteamClient() *NoopSteamClient {
	return &NoopSteamClient{}
}

// FetchGameDetails 获取游戏详情（返回模拟数据）
func (c *NoopSteamClient) FetchGameDetails(ctx context.Context, gameID string) (*gameAgg.GameAgg, error) {
	game, err := gameAgg.NewGameAgg(gameID, "Mock Game "+gameID)
	if err != nil {
		return nil, err
	}

	game.SetDescription("This is a mock game from Steam API")
	game.SetDeveloper("Mock Developer")
	game.SetPublisher("Mock Publisher")
	game.SetGenres([]string{"Action", "Adventure"})
	game.SetTags([]string{"Singleplayer", "Story Rich"})
	if err := game.SetMetacriticScore(80); err != nil {
		return nil, err
	}

	return game, nil
}
