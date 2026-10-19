package game

import (
	"testing"
	"time"

	valueObject "GList/internal/domain/value/game"
)

func TestRestoreGameRecord_PreservesLegacyFieldsAndPrices(t *testing.T) {
	updated := time.Date(2026, time.October, 18, 10, 0, 0, 0, time.UTC)
	priceAt := updated.Add(-time.Hour)
	record := GameRecord{
		ID: "legacy-123", Name: "Example", Description: "Description",
		Developer: "Studio", Publisher: "Publisher", Genres: []string{"RPG"}, Tags: []string{"story"},
		MetacriticScore: 0, OpenCriticScore: 91, UpdatedAt: updated,
		Prices: []StoredPrice{{Amount: 12.5, Currency: "USD", Timestamp: priceAt}},
	}

	game, err := RestoreGame(record)

	if err != nil {
		t.Fatalf("restore game: %v", err)
	}
	if got := game.ID(); got != record.ID {
		t.Fatalf("ID = %q, want %q", got, record.ID)
	}
	if game.MetacriticScore() != 0 || game.OpenCriticScore() != 91 {
		t.Fatalf("scores were not preserved: %d/%d", game.MetacriticScore(), game.OpenCriticScore())
	}
	if got := game.CurrentPrice(); got.GetPrice() != 12.5 || got.GetCurrency() != valueObject.USD || !got.GetTime().Equal(priceAt) {
		t.Fatalf("current price was not preserved: %#v", got)
	}
	if !game.UpdatedAt().Equal(updated) || len(game.PriceHistories()) != 1 {
		t.Fatalf("history or update time was not preserved")
	}
}
