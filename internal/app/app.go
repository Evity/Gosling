package app

import (
	"errors"
	"io"

	"GList/internal/application/service"
	"GList/internal/domain/repo"
	"GList/internal/infrastructure/client"
	"GList/internal/infrastructure/config"
	"GList/internal/infrastructure/interfaces/rest"
	"GList/internal/infrastructure/mq"
	persistence "GList/internal/infrastructure/persistence/memory"
)

// App 应用实例
type App struct {
	Config             *config.Config
	GameHandler        *rest.GameHandler
	GameCatalogHandler *rest.GameCatalogHandler
	PlatformHandler    *rest.PlatformHandler
	SupabaseAuth       *rest.SupabaseAuthHandler
	FilesHandler       *rest.FilesHandler
	closers            []io.Closer
}

// NewApp 创建应用实例
func NewApp(cfg *config.Config) *App {
	return newApp(cfg, persistence.NewMemoryGameRepository())
}

func newApp(cfg *config.Config, gameRepo repo.GameStore) *App {
	steamClient := client.NewNoopSteamClient()
	eventPublisher := mq.NewNoopEventPublisher()

	// 创建应用服务
	gameService := service.NewGameService(
		gameRepo,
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

func (a *App) Close() error {
	var closeErrors []error
	for i := len(a.closers) - 1; i >= 0; i-- {
		if err := a.closers[i].Close(); err != nil {
			closeErrors = append(closeErrors, err)
		}
	}
	a.closers = nil
	return errors.Join(closeErrors...)
}
