package service

import (
	"context"
	"fmt"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
	"GList/internal/domain/repo"
	valueObject "GList/internal/domain/value/game"
	"GList/internal/application/assembler"
	"GList/internal/application/dto"
	pkgErrors "GList/pkg/errors"
)

// SteamAPIClient Steam API 客户端接口
type SteamAPIClient interface {
	FetchGameDetails(ctx context.Context, gameID string) (*gameAgg.GameAgg, error)
}

// EventPublisher 事件发布者接口
type EventPublisher interface {
	Publish(ctx context.Context, events []gameAgg.DomainEvent) error
}

// GameService 游戏应用服务
type GameService struct {
	repo       repo.GameRepository
	queryRepo  repo.GameQueryRepository
	cache      repo.Cache
	steamAPI   SteamAPIClient
	publisher  EventPublisher
	assembler  *assembler.GameAssembler
	cacheTTL   time.Duration
}

// NewGameService 创建游戏应用服务
func NewGameService(
	repo repo.GameRepository,
	queryRepo repo.GameQueryRepository,
	cache repo.Cache,
	steamAPI SteamAPIClient,
	publisher EventPublisher,
) *GameService {
	return &GameService{
		repo:      repo,
		queryRepo: queryRepo,
		cache:     cache,
		steamAPI:  steamAPI,
		publisher: publisher,
		assembler: assembler.NewGameAssembler(),
		cacheTTL:  1 * time.Hour,
	}
}

// GetGameByID 获取游戏详情（带缓存）
func (s *GameService) GetGameByID(ctx context.Context, gameID string) (*dto.GameDTO, error) {
	if gameID == "" {
		return nil, pkgErrors.ErrInvalidGameID
	}

	// 1. 检查缓存
	cacheKey := repo.BuildCacheKey(repo.CacheKeyGame, gameID)
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
		if game, ok := cached.(*gameAgg.GameAgg); ok {
			return s.assembler.ToDTO(game), nil
		}
	}

	// 2. 查询仓储
	game, err := s.repo.FindByID(ctx, gameID)
	if err != nil {
		return nil, pkgErrors.Wrap(err, fmt.Sprintf("find game by id %s", gameID))
	}
	if game == nil {
		return nil, pkgErrors.ErrGameNotFound
	}

	// 3. 设置缓存
	_ = s.cache.Set(ctx, cacheKey, game, s.cacheTTL)

	return s.assembler.ToDTO(game), nil
}

// SearchGames 搜索游戏
func (s *GameService) SearchGames(ctx context.Context, req *dto.GameSearchRequest) (*dto.GameListDTO, error) {
	if err := req.Validate(); err != nil {
		return nil, pkgErrors.Wrap(err, "validate search request")
	}

	offset := (req.Page - 1) * req.PageSize

	games, total, err := s.repo.Search(ctx, req.Query, req.PageSize, offset)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "search games")
	}

	return s.assembler.ToListDTO(games, total, req.Page, req.PageSize), nil
}

// CreateGame 创建游戏
func (s *GameService) CreateGame(ctx context.Context, req *dto.GameCreateRequest) (*dto.GameDTO, error) {
	// 检查是否已存在
	exists, err := s.repo.Exists(ctx, req.ID)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "check game exists")
	}
	if exists {
		return nil, pkgErrors.ErrDuplicateGame
	}

	// 创建聚合根
	game, err := gameAgg.NewGameAgg(req.ID, req.Name)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "create game aggregate")
	}

	// 设置属性
	game.SetDescription(req.Description)
	game.SetDeveloper(req.Developer)
	game.SetPublisher(req.Publisher)
	game.SetGenres(req.Genres)
	game.SetTags(req.Tags)

	// 保存
	if err := s.repo.Save(ctx, game); err != nil {
		return nil, pkgErrors.Wrap(err, "save game")
	}

	// 清除相关缓存
	_ = s.cache.Delete(ctx, repo.BuildCacheKey(repo.CacheKeyGameList, "all"))

	return s.assembler.ToDTO(game), nil
}

// UpdateGame 更新游戏
func (s *GameService) UpdateGame(ctx context.Context, gameID string, req *dto.GameUpdateRequest) (*dto.GameDTO, error) {
	// 获取游戏
	game, err := s.repo.FindByID(ctx, gameID)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "find game")
	}
	if game == nil {
		return nil, pkgErrors.ErrGameNotFound
	}

	// 更新属性
	if req.Name != nil {
		// 游戏名称不可变，需要重新创建
		return nil, pkgErrors.NewDomainError("GAME_002", "game name cannot be changed", nil)
	}
	if req.Description != nil {
		game.SetDescription(*req.Description)
	}
	if req.Developer != nil {
		game.SetDeveloper(*req.Developer)
	}
	if req.Publisher != nil {
		game.SetPublisher(*req.Publisher)
	}
	if req.Genres != nil {
		game.SetGenres(req.Genres)
	}
	if req.Tags != nil {
		game.SetTags(req.Tags)
	}

	// 保存
	if err := s.repo.Save(ctx, game); err != nil {
		return nil, pkgErrors.Wrap(err, "save game")
	}

	// 发布领域事件
	if game.HasEvents() {
		events := game.PullEvents()
		if err := s.publisher.Publish(ctx, events); err != nil {
			// 记录日志但不返回错误
		}
	}

	// 清除缓存
	_ = s.cache.Delete(ctx, repo.BuildCacheKey(repo.CacheKeyGame, gameID))

	return s.assembler.ToDTO(game), nil
}

// UpdateGamePrice 更新游戏价格
func (s *GameService) UpdateGamePrice(ctx context.Context, gameID string, req *dto.PriceUpdateRequest) (*dto.GameDTO, error) {
	// 获取游戏
	game, err := s.repo.FindByID(ctx, gameID)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "find game")
	}
	if game == nil {
		return nil, pkgErrors.ErrGameNotFound
	}

	// 创建货币值对象
	currency, err := valueObject.NewCurrency(req.Currency)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "invalid currency")
	}

	// 创建价格历史值对象
	priceHistory, err := valueObject.NewPriceHistory(req.Price, currency)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "invalid price")
	}

	// 更新价格
	if err := game.UpdatePrice(priceHistory); err != nil {
		return nil, pkgErrors.Wrap(err, "update price")
	}

	// 保存
	if err := s.repo.Save(ctx, game); err != nil {
		return nil, pkgErrors.Wrap(err, "save game")
	}

	// 发布领域事件
	if game.HasEvents() {
		events := game.PullEvents()
		if err := s.publisher.Publish(ctx, events); err != nil {
			// 记录日志但不返回错误
		}
	}

	// 清除缓存
	_ = s.cache.Delete(ctx, repo.BuildCacheKey(repo.CacheKeyGame, gameID))

	return s.assembler.ToDTO(game), nil
}

// DeleteGame 删除游戏
func (s *GameService) DeleteGame(ctx context.Context, gameID string) error {
	exists, err := s.repo.Exists(ctx, gameID)
	if err != nil {
		return pkgErrors.Wrap(err, "check game exists")
	}
	if !exists {
		return pkgErrors.ErrGameNotFound
	}

	if err := s.repo.Delete(ctx, gameID); err != nil {
		return pkgErrors.Wrap(err, "delete game")
	}

	// 清除缓存
	_ = s.cache.Delete(ctx, repo.BuildCacheKey(repo.CacheKeyGame, gameID))

	return nil
}

// GetOnSaleGames 获取打折游戏
func (s *GameService) GetOnSaleGames(ctx context.Context, page, pageSize int) (*dto.GameListDTO, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	games, err := s.queryRepo.FindOnSale(ctx, pageSize, offset)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "find on sale games")
	}

	return s.assembler.ToListDTO(games, int64(len(games)), page, pageSize), nil
}

// GetTopRatedGames 获取评分最高的游戏
func (s *GameService) GetTopRatedGames(ctx context.Context, limit int) ([]dto.GameDTO, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	games, err := s.queryRepo.FindTopRated(ctx, limit)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "find top rated games")
	}

	return s.assembler.ToDTOList(games), nil
}

// SyncFromSteam 从 Steam 同步游戏数据
func (s *GameService) SyncFromSteam(ctx context.Context, gameID string) (*dto.GameDTO, error) {
	// 从 Steam API 获取数据
	steamGame, err := s.steamAPI.FetchGameDetails(ctx, gameID)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "fetch from steam api")
	}

	// 检查本地是否存在
	localGame, _ := s.repo.FindByID(ctx, gameID)

	if localGame == nil {
		// 新游戏，直接保存
		if err := s.repo.Save(ctx, steamGame); err != nil {
			return nil, pkgErrors.Wrap(err, "save steam game")
		}
		return s.assembler.ToDTO(steamGame), nil
	}

	// 合并数据（Steam 数据优先）
	localGame.SetDescription(steamGame.Description())
	localGame.SetDeveloper(steamGame.Developer())
	localGame.SetPublisher(steamGame.Publisher())
	localGame.SetGenres(steamGame.Genres())
	localGame.SetTags(steamGame.Tags())

	// 更新价格
	currentPrice := steamGame.CurrentPrice()
	if !currentPrice.IsZero() {
		_ = localGame.UpdatePrice(currentPrice)
	}

	// 保存
	if err := s.repo.Save(ctx, localGame); err != nil {
		return nil, pkgErrors.Wrap(err, "save merged game")
	}

	// 发布领域事件
	if localGame.HasEvents() {
		events := localGame.PullEvents()
		_ = s.publisher.Publish(ctx, events)
	}

	// 清除缓存
	_ = s.cache.Delete(ctx, repo.BuildCacheKey(repo.CacheKeyGame, gameID))

	return s.assembler.ToDTO(localGame), nil
}
