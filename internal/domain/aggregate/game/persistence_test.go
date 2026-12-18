package game

import (
	"testing"
	"time"

	valueObject "GList/internal/domain/value/game"
)

func TestRestoreGameRecord_EnforcesScoreRange(t *testing.T) {
	tests := []struct {
		name       string
		metacritic int
		openCritic int
		wantErr    bool
		wantScore  int
		wantCritic int
	}{
		{name: "lower bound", metacritic: 0, openCritic: 0, wantScore: 0, wantCritic: 0},
		{name: "upper bound", metacritic: 100, openCritic: 100, wantScore: 100, wantCritic: 100},
		{name: "metacritic below range", metacritic: -1, openCritic: 50, wantErr: true},
		{name: "metacritic above range", metacritic: 101, openCritic: 50, wantErr: true},
		{name: "opencritic below range", metacritic: 50, openCritic: -1, wantErr: true},
		{name: "opencritic above range", metacritic: 50, openCritic: 101, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := GameRecord{
				ID: "score-range", Name: "Example",
				MetacriticScore: tt.metacritic, OpenCriticScore: tt.openCritic,
			}

			game, err := RestoreGame(record)

			if (err != nil) != tt.wantErr {
				t.Fatalf("RestoreGame() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if game != nil {
					t.Fatalf("RestoreGame() = %#v, want nil game on rejected score", game)
				}
				return
			}
			if game.MetacriticScore() != tt.wantScore || game.OpenCriticScore() != tt.wantCritic {
				t.Fatalf("restored scores = %d/%d, want %d/%d",
					game.MetacriticScore(), game.OpenCriticScore(), tt.wantScore, tt.wantCritic)
			}
		})
	}
}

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
