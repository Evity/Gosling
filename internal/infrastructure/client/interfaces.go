package client

import (
	"context"

	gameAgg "GList/internal/domain/aggregate/game"
)

// SteamAPIClient Steam API 客户端接口
type SteamAPIClient interface {
	FetchGameDetails(ctx context.Context, appID string) (*gameAgg.GameAgg, error)
	FetchGameList(ctx context.Context, limit, offset int) ([]*gameAgg.GameAgg, error)
	FetchPriceInfo(ctx context.Context, appIDs []string) (map[string]PriceInfo, error)
}

// PriceInfo 价格信息
type PriceInfo struct {
	AppID           string
	Currency        string
	InitialPrice    float64
	FinalPrice      float64
	DiscountPercent int
}

// MetacriticClient Metacritic 客户端接口
type MetacriticClient interface {
	FetchScore(ctx context.Context, gameName string) (int, error)
}

// OpenCriticClient OpenCritic 客户端接口
type OpenCriticClient interface {
	FetchScore(ctx context.Context, gameName string) (int, error)
}
