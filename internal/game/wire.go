//go:build wireinject
// +build wireinject

package game

import (
	"game-service/internal/game/application"
	"game-service/internal/game/infrastructure"
	"game-service/internal/game/interfaces/api"
	"game-service/pkg/esclient"

	"github.com/google/wire"
)

func InitializeGameAPI() (*api.GameHandler, error) {
	wire.Build(
		esclient.NewESClient,
		infrastructure.NewESGameRepository,
		application.NewGameService,
		api.NewGameHandler,
		// 其他依赖...
	)
	return &api.GameHandler{}, nil
}
