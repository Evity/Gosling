package domain

import "time"

// 值对象
type PriceHistory struct {
    Price     float64   `json:"price"`
    Currency  string    `json:"currency"`
    Timestamp time.Time `json:"timestamp"`
}

// 实体
type Game struct {
    ID              string         `json:"id"`       // Steam AppID
    Name            string         `json:"name"`
    ReleaseDate     time.Time      `json:"release_date"`
    MetacriticScore int            `json:"metacritic_score"`
    OpenCriticScore int            `json:"opencritic_score"`
    PriceHistories  []PriceHistory `json:"price_histories"`
    // 其他业务字段...
}

// 领域服务接口
type GameRepository interface {
    FindByID(id string) (*Game, error)
    Search(query string) ([]*Game, error)
    Save(game *Game) error
}

// 领域事件示例
type PriceChangedEvent struct {
    GameID    string
    OldPrice  float64
    NewPrice  float64
    ChangedAt time.Time
}