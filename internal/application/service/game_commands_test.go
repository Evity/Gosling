package service_test

import (
	"GList/internal/application/dto"
	"GList/internal/application/service"
	"GList/internal/infrastructure/client"
	"context"
	"errors"
	"testing"

	gameAgg "GList/internal/domain/aggregate/game"

	persistence "GList/internal/infrastructure/persistence/memory"
	pkgErrors "GList/pkg/errors"
)

func TestUpdateCommitsOnlyRequestedFields(t *testing.T) {
	// Given
	svc, _ := newGameService()
	ctx := context.Background()
	if _, err := svc.CreateGame(ctx, &dto.GameCreateRequest{ID: "one", Name: "Sample", Developer: "original"}); err != nil {
		t.Fatal(err)
	}
	description, publisher := "description", "publisher"

	// When
	updated, err := svc.UpdateGame(ctx, "one", &dto.GameUpdateRequest{
		Description: &description, Publisher: &publisher, Genres: []string{"Action"}, Tags: []string{"Singleplayer"},
	})
	// Then
	if err != nil {
		t.Fatal(err)
	}
	if updated.Description != description || updated.Publisher != publisher || updated.Developer != "original" || len(updated.Tags) != 1 || len(updated.Genres) != 1 {
		t.Fatalf("unexpected committed fields %+v", updated)
	}
}

func TestDeleteMakesGameUnavailable(t *testing.T) {
	// Given
	svc, store := newGameService()
	ctx := context.Background()
	if _, err := svc.CreateGame(ctx, &dto.GameCreateRequest{ID: "one", Name: "Sample"}); err != nil {
		t.Fatal(err)
	}

	// When
	err := svc.DeleteGame(ctx, "one")
	// Then
	if err != nil {
		t.Fatal(err)
	}
	game, findErr := store.FindByID(ctx, "one")
	if findErr != nil || game != nil {
		t.Fatalf("deleted game remains: %+v err=%v", game, findErr)
	}
}

func TestCommandsRejectMissingGame(t *testing.T) {
	svc, _ := newGameService()
	ctx := context.Background()
	cases := []struct {
		name string
		call func() error
	}{
		{"read", func() error { _, err := svc.GetGameByID(ctx, "missing"); return err }},
		{"update", func() error { _, err := svc.UpdateGame(ctx, "missing", &dto.GameUpdateRequest{}); return err }},
		{"price", func() error {
			_, err := svc.UpdateGamePrice(ctx, "missing", &dto.PriceUpdateRequest{Price: 5, Currency: "USD"})
			return err
		}},
		{"delete", func() error { return svc.DeleteGame(ctx, "missing") }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, pkgErrors.ErrGameNotFound) {
				t.Fatalf("missing game error=%v", err)
			}
		})
	}
}

func TestInvalidUpdateLeavesStoredStateUntouched(t *testing.T) {
	// Given
	svc, _ := newGameService()
	ctx := context.Background()
	if _, err := svc.CreateGame(ctx, &dto.GameCreateRequest{ID: "one", Name: "Sample", Description: "original"}); err != nil {
		t.Fatal(err)
	}
	name, description := "rename", "changed"

	// When
	_, err := svc.UpdateGame(ctx, "one", &dto.GameUpdateRequest{Name: &name, Description: &description})

	// Then
	var domainError *pkgErrors.DomainError
	if !errors.As(err, &domainError) || domainError.Code != "GAME_002" {
		t.Fatalf("immutable name error=%v", err)
	}
	game, findErr := svc.GetGameByID(ctx, "one")
	if findErr != nil || game.Description != "original" || game.Name != "Sample" {
		t.Fatalf("failed update changed state: %+v err=%v", game, findErr)
	}
}

type fixedSteamClient struct {
	game *gameAgg.GameAgg
	err  error
}

func (c fixedSteamClient) FetchGameDetails(context.Context, string) (*gameAgg.GameAgg, error) {
	return c.game, c.err
}

func TestSyncCreatesOrMergesCurrentGame(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(map[bool]string{false: "new", true: "existing"}[existing], func(t *testing.T) {
			// Given
			store := persistence.NewMemoryGameRepository()
			svc := service.NewGameService(store, client.NewNoopSteamClient(), &recordingPublisher{})
			if existing {
				if _, err := svc.CreateGame(context.Background(), &dto.GameCreateRequest{ID: "one", Name: "Local Name"}); err != nil {
					t.Fatal(err)
				}
			}

			// When
			game, err := svc.SyncFromSteam(context.Background(), "one")
			// Then
			if err != nil {
				t.Fatal(err)
			}
			if game.Developer != "Mock Developer" || game.Description == "" || (existing && game.Name != "Local Name") {
				t.Fatalf("unexpected sync %+v", game)
			}
		})
	}
}

func TestSyncPreservesUpstreamAndIdentityErrors(t *testing.T) {
	mismatch, err := gameAgg.NewGameAgg("other", "Other")
	if err != nil {
		t.Fatal(err)
	}
	upstreamErr := errors.New("upstream unavailable")
	cases := []struct {
		name string
		api  fixedSteamClient
		want error
	}{
		{"upstream", fixedSteamClient{err: upstreamErr}, upstreamErr},
		{"missing", fixedSteamClient{}, pkgErrors.ErrGameNotFound},
		{"identity", fixedSteamClient{game: mismatch}, pkgErrors.ErrInvalidGameID},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			store := persistence.NewMemoryGameRepository()
			svc := service.NewGameService(store, tt.api, &recordingPublisher{})
			_, syncErr := svc.SyncFromSteam(context.Background(), "one")
			if !errors.Is(syncErr, tt.want) {
				t.Fatalf("sync error=%v; want %v", syncErr, tt.want)
			}
		})
	}
}

func TestTopRatedUsesDefaultAndStableOrder(t *testing.T) {
	// Given
	svc, store := newGameService()
	seedGames(t, store, 12, false)

	// When
	games, err := svc.GetTopRatedGames(context.Background(), 0)
	// Then
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 10 || games[0].ID != "game-00000" || games[9].ID != "game-00009" {
		t.Fatalf("unexpected top rated default %+v", games)
	}
}
