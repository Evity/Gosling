package service

import (
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
	valueObject "GList/internal/domain/value/game"
)

// PriceComparisonService 价格比较领域服务
type PriceComparisonService struct{}

// NewPriceComparisonService 创建价格比较服务
func NewPriceComparisonService() *PriceComparisonService {
	return &PriceComparisonService{}
}

// CompareResult 比较结果
type CompareResult struct {
	IsDiscounted       bool
	DiscountPercentage float64
	PriceDifference    float64
	Currency           valueObject.Currency
}

// ComparePrices 比较两个价格
func (s *PriceComparisonService) ComparePrices(
	current valueObject.PriceHistory,
	original valueObject.PriceHistory,
) (*CompareResult, error) {
	isDiscounted, err := current.IsDiscounted(original)
	if err != nil {
		return nil, err
	}

	percentage, err := current.DiscountPercentage(original)
	if err != nil {
		return nil, err
	}

	return &CompareResult{
		IsDiscounted:       isDiscounted,
		DiscountPercentage: percentage,
		PriceDifference:    original.GetPrice() - current.GetPrice(),
		Currency:           current.GetCurrency(),
	}, nil
}

// GameSyncService 游戏同步领域服务
type GameSyncService struct{}

// NewGameSyncService 创建游戏同步服务
func NewGameSyncService() *GameSyncService {
	return &GameSyncService{}
}

// SyncResult 同步结果
type SyncResult struct {
	Created int
	Updated int
	Failed  int
	Errors  []error
}

// MergeGames 合并游戏数据
func (s *GameSyncService) MergeGames(
	ctx context.Context,
	local *gameAgg.GameAgg,
	remote *gameAgg.GameAgg,
) (*gameAgg.GameAgg, error) {
	if local == nil {
		return remote, nil
	}

	// 合并逻辑：远程数据优先
	if remote.Description() != "" {
		local.SetDescription(remote.Description())
	}
	if remote.Developer() != "" {
		local.SetDeveloper(remote.Developer())
	}
	if remote.Publisher() != "" {
		local.SetPublisher(remote.Publisher())
	}
	if len(remote.Genres()) > 0 {
		local.SetGenres(remote.Genres())
	}
	if len(remote.Tags()) > 0 {
		local.SetTags(remote.Tags())
	}

	// 更新价格
	remotePrice := remote.CurrentPrice()
	if !remotePrice.IsZero() {
		if err := local.UpdatePrice(remotePrice); err != nil {
			return nil, err
		}
	}

	return local, nil
}
