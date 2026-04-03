package app

import (
	"GList/internal/application/service"
	"GList/internal/infrastructure/cache"
	"GList/internal/infrastructure/client"
	"GList/internal/infrastructure/config"
	"GList/internal/infrastructure/interfaces/rest"
	"GList/internal/infrastructure/mq"
	persistence "GList/internal/infrastructure/persistence/memory"
)

// App 应用实例
type App struct {
	Config      *config.Config
	GameHandler *rest.GameHandler
}

// NewApp 创建应用实例
func NewApp(cfg *config.Config) *App {
	// 创建基础设施层组件
	gameRepo := persistence.NewMemoryGameRepository()
	gameQueryRepo := persistence.NewMemoryGameQueryRepository(gameRepo)
	cacheImpl := cache.NewMemoryCache()
	steamClient := client.NewNoopSteamClient()
	eventPublisher := mq.NewNoopEventPublisher()

	// 创建应用服务
	gameService := service.NewGameService(
		gameRepo,
		gameQueryRepo,
		cacheImpl,
		steamClient,
		eventPublisher,
	)

	// 创建 HTTP Handler
	gameHandler := rest.NewGameHandler(gameService)

	return &App{
		Config:      cfg,
		GameHandler: gameHandler,
	}
}
