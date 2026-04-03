package factory

import (
	"time"

	gameAgg "GList/internal/domain/aggregate/game"
	valueObject "GList/internal/domain/value/game"
)

// GameFactory 游戏工厂
type GameFactory struct{}

// NewGameFactory 创建游戏工厂
func NewGameFactory() *GameFactory {
	return &GameFactory{}
}

// CreateGameInput 创建游戏输入
type CreateGameInput struct {
	ID              string
	Name            string
	Description     string
	ReleaseDate     time.Time
	Developer       string
	Publisher       string
	Genres          []string
	Tags            []string
	MetacriticScore int
	OpenCriticScore int
	Price           float64
	Currency        string
}

// Create 创建游戏聚合
func (f *GameFactory) Create(input CreateGameInput) (*gameAgg.GameAgg, error) {
	game, err := gameAgg.NewGameAgg(input.ID, input.Name)
	if err != nil {
		return nil, err
	}

	game.SetDescription(input.Description)
	game.SetDeveloper(input.Developer)
	game.SetPublisher(input.Publisher)
	game.SetGenres(input.Genres)
	game.SetTags(input.Tags)

	if !input.ReleaseDate.IsZero() {
		if err := game.SetReleaseDate(input.ReleaseDate); err != nil {
			return nil, err
		}
	}

	if input.MetacriticScore > 0 {
		if err := game.SetMetacriticScore(input.MetacriticScore); err != nil {
			return nil, err
		}
	}

	if input.OpenCriticScore > 0 {
		if err := game.SetOpenCriticScore(input.OpenCriticScore); err != nil {
			return nil, err
		}
	}

	if input.Price > 0 && input.Currency != "" {
		currency, err := valueObject.NewCurrency(input.Currency)
		if err != nil {
			return nil, err
		}
		priceHistory, err := valueObject.NewPriceHistory(input.Price, currency)
		if err != nil {
			return nil, err
		}
		if err := game.UpdatePrice(priceHistory); err != nil {
			return nil, err
		}
	}

	return game, nil
}
