package game

import (
	"fmt"
	"time"

	valueObject "GList/internal/domain/value/game"
)

type StoredPrice struct {
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	Timestamp time.Time `json:"timestamp"`
}

type GameRecord struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Description     string        `json:"description,omitempty"`
	ReleaseDate     time.Time     `json:"release_date,omitempty"`
	Developer       string        `json:"developer,omitempty"`
	Publisher       string        `json:"publisher,omitempty"`
	Genres          []string      `json:"genres,omitempty"`
	Tags            []string      `json:"tags,omitempty"`
	MetacriticScore int           `json:"metacritic_score,omitempty"`
	OpenCriticScore int           `json:"opencritic_score,omitempty"`
	Prices          []StoredPrice `json:"price_histories,omitempty"`
	CurrentPrice    *StoredPrice  `json:"current_price,omitempty"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

func (g *GameAgg) ToRecord() GameRecord {
	if g == nil {
		return GameRecord{}
	}
	record := GameRecord{
		ID: g.id, Name: g.name, Description: g.description, ReleaseDate: g.releaseDate,
		Developer: g.developer, Publisher: g.publisher, Genres: cloneStrings(g.genres), Tags: cloneStrings(g.tags),
		MetacriticScore: g.metacriticScore, OpenCriticScore: g.openCriticScore, UpdatedAt: g.updatedAt,
		Prices: make([]StoredPrice, 0, len(g.priceHistories)),
	}
	for _, price := range g.priceHistories {
		record.Prices = append(record.Prices, priceToRecord(price))
	}
	if !g.currentPrice.IsZero() {
		price := priceToRecord(g.currentPrice)
		record.CurrentPrice = &price
	}
	return record
}

func RestoreGame(record GameRecord) (*GameAgg, error) {
	game, err := NewGameAgg(record.ID, record.Name)
	if err != nil {
		return nil, fmt.Errorf("restore game identity: %w", err)
	}
	if err := validateRestoredScores(record); err != nil {
		return nil, fmt.Errorf("restore game %q: %w", record.ID, err)
	}
	game.description = record.Description
	game.releaseDate = record.ReleaseDate
	game.developer = record.Developer
	game.publisher = record.Publisher
	game.genres = cloneStrings(record.Genres)
	game.tags = cloneStrings(record.Tags)
	game.metacriticScore = record.MetacriticScore
	game.openCriticScore = record.OpenCriticScore
	game.updatedAt = record.UpdatedAt
	game.priceHistories = make([]valueObject.PriceHistory, 0, len(record.Prices))
	for _, stored := range record.Prices {
		price, priceErr := priceFromRecord(stored)
		if priceErr != nil {
			return nil, fmt.Errorf("restore game %q price: %w", record.ID, priceErr)
		}
		game.priceHistories = append(game.priceHistories, price)
	}
	if record.CurrentPrice != nil {
		game.currentPrice, err = priceFromRecord(*record.CurrentPrice)
		if err != nil {
			return nil, fmt.Errorf("restore game %q current price: %w", record.ID, err)
		}
	} else if len(game.priceHistories) > 0 {
		game.currentPrice = game.priceHistories[len(game.priceHistories)-1]
	}
	return game, nil
}

func validateRestoredScores(record GameRecord) error {
	if record.MetacriticScore < 0 || record.MetacriticScore > 100 {
		return fmt.Errorf("metacritic score %d must be between 0 and 100", record.MetacriticScore)
	}
	if record.OpenCriticScore < 0 || record.OpenCriticScore > 100 {
		return fmt.Errorf("opencritic score %d must be between 0 and 100", record.OpenCriticScore)
	}
	return nil
}

func priceToRecord(price valueObject.PriceHistory) StoredPrice {
	return StoredPrice{Amount: price.GetPrice(), Currency: price.GetCurrency().Code(), Timestamp: price.GetTime()}
}

func priceFromRecord(record StoredPrice) (valueObject.PriceHistory, error) {
	currency, err := valueObject.NewCurrency(record.Currency)
	if err != nil {
		return valueObject.PriceHistory{}, err
	}
	return valueObject.NewPriceHistoryWithTime(record.Amount, currency, record.Timestamp)
}
