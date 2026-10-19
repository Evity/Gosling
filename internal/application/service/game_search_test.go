package service_test

import (
	"GList/internal/application/dto"
	"GList/internal/application/service"
	"GList/internal/domain/repo"
	"GList/internal/infrastructure/client"
	"GList/internal/infrastructure/mq"
	"context"
	"fmt"
	"testing"

	gameAgg "GList/internal/domain/aggregate/game"

	valueObject "GList/internal/domain/value/game"

	persistence "GList/internal/infrastructure/persistence/memory"
)

func newGameService() (*service.GameService, repo.GameRepository) {
	store := persistence.NewMemoryGameRepository()
	return service.NewGameService(store, client.NewNoopSteamClient(), mq.NewNoopEventPublisher()), store
}

func seedGames(t *testing.T, store repo.GameRepository, count int, sale bool) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < count; i++ {
		game, err := gameAgg.NewGameAgg(fmt.Sprintf("game-%05d", i), "Sample Game")
		if err != nil {
			t.Fatal(err)
		}
		game.SetGenres([]string{"Action"})
		if sale {
			for _, amount := range []float64{100, 50} {
				price, err := valueObject.NewPriceHistory(amount, valueObject.USD)
				if err != nil {
					t.Fatal(err)
				}
				if err := game.UpdatePrice(price); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := store.Save(ctx, game); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSearchGamesReturnsLastPageBeyondTenThousand(t *testing.T) {
	// Given
	svc, store := newGameService()
	seedGames(t, store, 10001, false)

	// When
	result, err := svc.SearchGames(context.Background(), &dto.GameSearchRequest{Page: 101, PageSize: 100})
	// Then
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Games) != 1 || result.Total != 10001 || result.TotalPages != 101 {
		t.Fatalf("expected final record and complete count, got items=%d total=%d pages=%d", len(result.Games), result.Total, result.TotalPages)
	}
}

func TestSearchGamesCountsAllFilteredMatches(t *testing.T) {
	// Given
	svc, store := newGameService()
	seedGames(t, store, 10001, false)

	// When
	result, err := svc.SearchGames(context.Background(), &dto.GameSearchRequest{Genres: []string{"Action"}, Page: 1, PageSize: 100})
	// Then
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 10001 {
		t.Fatalf("filtered total=%d; want 10001", result.Total)
	}
}

func TestOnSaleGamesReturnsLastPageBeyondOneThousand(t *testing.T) {
	// Given
	svc, store := newGameService()
	seedGames(t, store, 1001, true)

	// When
	result, err := svc.GetOnSaleGames(context.Background(), 11, 100)
	// Then
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Games) != 1 || result.Total != 1001 || result.TotalPages != 11 {
		t.Fatalf("sale final page items=%d total=%d pages=%d; want 1,1001,11", len(result.Games), result.Total, result.TotalPages)
	}
}
