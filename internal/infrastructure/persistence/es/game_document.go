package persistence

import (
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
	valueObject "GList/internal/domain/value/game"
)

// GameDocument ES 文档结构
type GameDocument struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Description     string          `json:"description,omitempty"`
	ReleaseDate     *time.Time      `json:"release_date,omitempty"`
	Developer       string          `json:"developer,omitempty"`
	Publisher       string          `json:"publisher,omitempty"`
	Genres          []string        `json:"genres,omitempty"`
	Tags            []string        `json:"tags,omitempty"`
	MetacriticScore int             `json:"metacritic_score,omitempty"`
	OpenCriticScore int             `json:"opencritic_score,omitempty"`
	CurrentPrice    *PriceDocument  `json:"current_price,omitempty"`
	PriceHistories  []PriceDocument `json:"price_histories,omitempty"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// PriceDocument 价格文档结构
type PriceDocument struct {
	Price    float64   `json:"price"`
	Currency string    `json:"currency"`
	Time     time.Time `json:"time"`
}

// NewGameDocument 从聚合创建文档
func NewGameDocument(game *gameAgg.GameAgg) *GameDocument {
	doc := &GameDocument{
		ID:              game.ID(),
		Name:            game.Name(),
		Description:     game.Description(),
		Developer:       game.Developer(),
		Publisher:       game.Publisher(),
		Genres:          game.Genres(),
		Tags:            game.Tags(),
		MetacriticScore: game.MetacriticScore(),
		OpenCriticScore: game.OpenCriticScore(),
		UpdatedAt:       game.UpdatedAt(),
	}

	releaseDate := game.ReleaseDate()
	if !releaseDate.IsZero() {
		doc.ReleaseDate = &releaseDate
	}

	currentPrice := game.CurrentPrice()
	if !currentPrice.IsZero() {
		doc.CurrentPrice = &PriceDocument{
			Price:    currentPrice.GetPrice(),
			Currency: currentPrice.GetCurrency().Code(),
			Time:     currentPrice.GetTime(),
		}
	}

	priceHistories := game.PriceHistories()
	if len(priceHistories) > 0 {
		doc.PriceHistories = make([]PriceDocument, len(priceHistories))
		for i, ph := range priceHistories {
			doc.PriceHistories[i] = PriceDocument{
				Price:    ph.GetPrice(),
				Currency: ph.GetCurrency().Code(),
				Time:     ph.GetTime(),
			}
		}
	}

	return doc
}

// ToAggregate 从文档转换为聚合
func (d *GameDocument) ToAggregate() (*gameAgg.GameAgg, error) {
	game, err := gameAgg.NewGameAgg(d.ID, d.Name)
	if err != nil {
		return nil, err
	}

	game.SetDescription(d.Description)
	game.SetDeveloper(d.Developer)
	game.SetPublisher(d.Publisher)
	game.SetGenres(d.Genres)
	game.SetTags(d.Tags)

	if d.ReleaseDate != nil {
		if err := game.SetReleaseDate(*d.ReleaseDate); err != nil {
			return nil, err
		}
	}

	if d.MetacriticScore > 0 {
		if err := game.SetMetacriticScore(d.MetacriticScore); err != nil {
			return nil, err
		}
	}

	if d.OpenCriticScore > 0 {
		if err := game.SetOpenCriticScore(d.OpenCriticScore); err != nil {
			return nil, err
		}
	}

	// 恢复价格历史
	for _, ph := range d.PriceHistories {
		currency, err := valueObject.NewCurrency(ph.Currency)
		if err != nil {
			continue
		}
		priceHistory, err := valueObject.NewPriceHistoryWithTime(ph.Price, currency, ph.Time)
		if err != nil {
			continue
		}
		if err = game.UpdatePrice(priceHistory); err != nil {
			return nil, err
		}
	}

	return game, nil
}
