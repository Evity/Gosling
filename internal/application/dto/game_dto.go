package dto

import (
	"fmt"
	"time"

	pkgErrors "GList/pkg/errors"
)

// GameDTO 游戏数据传输对象
type GameDTO struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Description     string     `json:"description,omitempty"`
	ReleaseDate     *time.Time `json:"release_date,omitempty"`
	Developer       string     `json:"developer,omitempty"`
	Publisher       string     `json:"publisher,omitempty"`
	Genres          []string   `json:"genres,omitempty"`
	Tags            []string   `json:"tags,omitempty"`
	MetacriticScore int        `json:"metacritic_score,omitempty"`
	OpenCriticScore int        `json:"opencritic_score,omitempty"`
	CurrentPrice    *PriceDTO  `json:"current_price,omitempty"`
	PriceHistories  []PriceDTO `json:"price_histories,omitempty"`
	IsOnSale        bool       `json:"is_on_sale"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PriceDTO 价格数据传输对象
type PriceDTO struct {
	Price    float64   `json:"price"`
	Currency string    `json:"currency"`
	Time     time.Time `json:"time"`
}

// GameListDTO 游戏列表数据传输对象
type GameListDTO struct {
	Games      []GameDTO `json:"games"`
	Total      int64     `json:"total"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
	TotalPages int       `json:"total_pages"`
}

// GameSearchRequest 游戏搜索请求
type GameSearchRequest struct {
	Query    string   `json:"query" form:"query"`
	Genres   []string `json:"genres" form:"genres"`
	MinPrice *float64 `json:"min_price" form:"min_price"`
	MaxPrice *float64 `json:"max_price" form:"max_price"`
	OnSale   *bool    `json:"on_sale" form:"on_sale"`
	Page     int      `json:"page" form:"page"`
	PageSize int      `json:"page_size" form:"page_size"`
}

// GameCreateRequest 创建游戏请求
type GameCreateRequest struct {
	ID          string   `json:"id" binding:"required"`
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Developer   string   `json:"developer"`
	Publisher   string   `json:"publisher"`
	Genres      []string `json:"genres"`
	Tags        []string `json:"tags"`
}

// GameUpdateRequest 更新游戏请求
type GameUpdateRequest struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Developer   *string  `json:"developer"`
	Publisher   *string  `json:"publisher"`
	Genres      []string `json:"genres"`
	Tags        []string `json:"tags"`
}

// PriceUpdateRequest 价格更新请求
type PriceUpdateRequest struct {
	Price    float64 `json:"price" binding:"gte=0"`
	Currency string  `json:"currency" binding:"required"`
}

// Validate 验证搜索请求参数
func (r *GameSearchRequest) Validate() error {
	if r == nil {
		return pkgErrors.ErrInvalidInput
	}
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 || r.PageSize > 100 {
		r.PageSize = 20
	}
	maxInt := int(^uint(0) >> 1)
	if r.Page-1 > maxInt/r.PageSize {
		return fmt.Errorf("page offset exceeds integer range: %w", pkgErrors.ErrInvalidInput)
	}
	return nil
}
