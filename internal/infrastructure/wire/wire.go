//go:build wireinject
// +build wireinject

package wire

import (
	"GList/internal/application/service"
	"GList/internal/infrastructure/api"
	"GList/internal/infrastructure/interfaces/rest"

	"github.com/google/wire"
)

// ProviderSet 依赖注入 provider 集合
var ProviderSet = wire.NewSet(
	// 基础设施层
	// persistence.NewESGameRepository,
	// cache.NewRedisCache,
	// mq.NewRabbitMQPublisher,

	// 应用层
	// service.NewGameService,

	// 接口层
	// rest.NewGameHandler,
	// api.NewGameHandler,
)

// InitializeGameHandler 初始化游戏处理器
// func InitializeGameHandler() (*rest.GameHandler, error) {
// 	wire.Build(ProviderSet)
// 	return nil, nil
// }

// InitializeAPIGameHandler 初始化 API 游戏处理器
// func InitializeAPIGameHandler() (*api.GameHandler, error) {
// 	wire.Build(ProviderSet)
// 	return nil, nil
// }

// 临时占位，避免未使用导入错误
var (
	_ = service.GameService{}
	_ = api.GameHandler{}
	_ = rest.GameHandler{}
)
