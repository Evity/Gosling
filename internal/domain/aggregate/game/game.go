package game

import (
	"errors"
	"slices"
	"time"

	valueObject "GList/internal/domain/value/game"
)

// GameAgg 游戏聚合根
type GameAgg struct {
	id              string
	name            string
	description     string
	releaseDate     time.Time
	developer       string
	publisher       string
	genres          []string
	tags            []string
	metacriticScore int
	openCriticScore int
	priceHistories  []valueObject.PriceHistory
	currentPrice    valueObject.PriceHistory
	updatedAt       time.Time
	events          []DomainEvent
}

// DomainEvent 领域事件接口
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
	AggregateID() string
}

// PriceChangedEvent 价格变更事件
type PriceChangedEvent struct {
	GameID      string
	OldPrice    float64
	NewPrice    float64
	OldCurrency valueObject.Currency
	NewCurrency valueObject.Currency
	ChangedAt   time.Time
}

func (e PriceChangedEvent) EventName() string     { return "game.price_changed" }
func (e PriceChangedEvent) OccurredAt() time.Time { return e.ChangedAt }
func (e PriceChangedEvent) AggregateID() string   { return e.GameID }

// NewGameAgg 创建游戏聚合根
func NewGameAgg(id, name string) (*GameAgg, error) {
	if id == "" {
		return nil, errors.New("game id cannot be empty")
	}
	if name == "" {
		return nil, errors.New("game name cannot be empty")
	}
	return &GameAgg{
		id:        id,
		name:      name,
		updatedAt: time.Now(),
		events:    make([]DomainEvent, 0),
	}, nil
}

// Getters
func (g *GameAgg) ID() string                                 { return g.id }
func (g *GameAgg) Name() string                               { return g.name }
func (g *GameAgg) Description() string                        { return g.description }
func (g *GameAgg) ReleaseDate() time.Time                     { return g.releaseDate }
func (g *GameAgg) Developer() string                          { return g.developer }
func (g *GameAgg) Publisher() string                          { return g.publisher }
func (g *GameAgg) Genres() []string                           { return slices.Clone(g.genres) }
func (g *GameAgg) Tags() []string                             { return slices.Clone(g.tags) }
func (g *GameAgg) MetacriticScore() int                       { return g.metacriticScore }
func (g *GameAgg) OpenCriticScore() int                       { return g.openCriticScore }
func (g *GameAgg) PriceHistories() []valueObject.PriceHistory { return slices.Clone(g.priceHistories) }
func (g *GameAgg) CurrentPrice() valueObject.PriceHistory     { return g.currentPrice }
func (g *GameAgg) UpdatedAt() time.Time                       { return g.updatedAt }

// SetDescription 设置描述
func (g *GameAgg) SetDescription(desc string) {
	g.description = desc
	g.updatedAt = time.Now()
}

// SetReleaseDate 设置发布日期
func (g *GameAgg) SetReleaseDate(date time.Time) error {
	if date.After(time.Now().AddDate(10, 0, 0)) {
		return errors.New("release date cannot be more than 10 years in the future")
	}
	g.releaseDate = date
	g.updatedAt = time.Now()
	return nil
}

// SetDeveloper 设置开发商
func (g *GameAgg) SetDeveloper(developer string) {
	g.developer = developer
	g.updatedAt = time.Now()
}

// SetPublisher 设置发行商
func (g *GameAgg) SetPublisher(publisher string) {
	g.publisher = publisher
	g.updatedAt = time.Now()
}

// SetGenres 设置游戏类型
func (g *GameAgg) SetGenres(genres []string) {
	g.genres = slices.Clone(genres)
	g.updatedAt = time.Now()
}

// SetTags 设置标签
func (g *GameAgg) SetTags(tags []string) {
	g.tags = slices.Clone(tags)
	g.updatedAt = time.Now()
}

// SetMetacriticScore 设置 Metacritic 评分
func (g *GameAgg) SetMetacriticScore(score int) error {
	if score < 0 || score > 100 {
		return errors.New("metacritic score must be between 0 and 100")
	}
	g.metacriticScore = score
	g.updatedAt = time.Now()
	return nil
}

// SetOpenCriticScore 设置 OpenCritic 评分
func (g *GameAgg) SetOpenCriticScore(score int) error {
	if score < 0 || score > 100 {
		return errors.New("opencritic score must be between 0 and 100")
	}
	g.openCriticScore = score
	g.updatedAt = time.Now()
	return nil
}

// UpdatePrice 更新价格（业务方法）
func (g *GameAgg) UpdatePrice(newPrice valueObject.PriceHistory) error {
	if newPrice.IsZero() {
		return errors.New("price cannot be zero value")
	}

	oldPrice := g.currentPrice

	// 记录价格历史
	g.priceHistories = append(g.priceHistories, newPrice)
	g.currentPrice = newPrice
	g.updatedAt = time.Now()

	// 发布领域事件
	if !oldPrice.IsZero() {
		g.events = append(g.events, PriceChangedEvent{
			GameID:      g.id,
			OldPrice:    oldPrice.GetPrice(),
			NewPrice:    newPrice.GetPrice(),
			OldCurrency: oldPrice.GetCurrency(),
			NewCurrency: newPrice.GetCurrency(),
			ChangedAt:   time.Now(),
		})
	}

	return nil
}

// IsOnSale 检查是否正在打折
func (g *GameAgg) IsOnSale() bool {
	if len(g.priceHistories) < 2 {
		return false
	}

	// 比较当前价格与历史最高价
	var maxPrice float64
	for _, ph := range g.priceHistories[:len(g.priceHistories)-1] {
		if ph.GetPrice() > maxPrice {
			maxPrice = ph.GetPrice()
		}
	}

	return g.currentPrice.GetPrice() < maxPrice
}

// PullEvents 获取并清空领域事件
func (g *GameAgg) PullEvents() []DomainEvent {
	events := g.events
	g.events = make([]DomainEvent, 0)
	return events
}

// HasEvents 检查是否有未处理的事件
func (g *GameAgg) HasEvents() bool {
	return len(g.events) > 0
}
