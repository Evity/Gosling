package repo

import (
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
)

// GameRepository 游戏仓储接口
type GameRepository interface {
	// FindByID 根据ID查找游戏
	FindByID(ctx context.Context, id string) (*gameAgg.GameAgg, error)

	// FindByIDs 根据多个ID批量查找游戏
	FindByIDs(ctx context.Context, ids []string) ([]*gameAgg.GameAgg, error)

	// Search 搜索游戏
	Search(ctx context.Context, query string, limit, offset int) ([]*gameAgg.GameAgg, int64, error)

	// Save 保存游戏
	Save(ctx context.Context, game *gameAgg.GameAgg) error

	// SaveAll 批量保存游戏
	SaveAll(ctx context.Context, games []*gameAgg.GameAgg) error

	// Delete 删除游戏
	Delete(ctx context.Context, id string) error

	// Exists 检查游戏是否存在
	Exists(ctx context.Context, id string) (bool, error)
}

// GameQueryRepository 游戏查询仓储接口（CQRS 读模型）
type GameQueryRepository interface {
	// FindByDeveloper 根据开发商查找游戏
	FindByDeveloper(ctx context.Context, developer string, limit, offset int) ([]*gameAgg.GameAgg, error)

	// FindByPublisher 根据发行商查找游戏
	FindByPublisher(ctx context.Context, publisher string, limit, offset int) ([]*gameAgg.GameAgg, error)

	// FindByGenre 根据类型查找游戏
	FindByGenre(ctx context.Context, genre string, limit, offset int) ([]*gameAgg.GameAgg, error)

	// FindByPriceRange 根据价格范围查找游戏
	FindByPriceRange(ctx context.Context, minPrice, maxPrice float64, limit, offset int) ([]*gameAgg.GameAgg, error)

	// FindOnSale 查找正在打折的游戏
	FindOnSale(ctx context.Context, limit, offset int) ([]*gameAgg.GameAgg, error)

	// FindTopRated 查找评分最高的游戏
	FindTopRated(ctx context.Context, limit int) ([]*gameAgg.GameAgg, error)

	// FindRecentlyUpdated 查找最近更新的游戏
	FindRecentlyUpdated(ctx context.Context, limit int) ([]*gameAgg.GameAgg, error)
}
