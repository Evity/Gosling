package persistence_test

import (
	"GList/internal/domain/repo"
	"context"
	"errors"
	"math"
	"strconv"
	"testing"
	"time"

	gameAgg "GList/internal/domain/aggregate/game"

	valueObject "GList/internal/domain/value/game"
	persistence "GList/internal/infrastructure/persistence/memory"
	pkgErrors "GList/pkg/errors"
)

func TestMemoryGameRepositoryQueryFiltersSortsAndPaginates(t *testing.T) {
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	games := []*gameAgg.GameAgg{
		newQueryGame(t, "b", "Beta", "Acme", "Pub", []string{"RPG", "Action"}, 80, 2),
		newQueryGame(t, "a", "Alpha", "Acme", "Pub", []string{"Strategy"}, 95, 1),
		newQueryGame(t, "c", "Gamma", "Other", "Pub", []string{"RPG"}, 95, 3),
	}
	if err := store.SaveAll(ctx, games); err != nil {
		t.Fatal(err)
	}
	queryStore := repo.GameStore(store)
	min, max := 10.0, 20.0
	page, err := queryStore.Query(ctx, repo.GameQuery{
		Text: "a", Genres: []string{"Strategy", "RPG"}, MinPrice: &min, MaxPrice: &max,
		Developer: "Acme", Publisher: "Pub", Sort: repo.GameSortRatingDesc, Limit: 1, Offset: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Games) != 1 || page.Games[0].ID() != "a" {
		t.Fatalf("unexpected filtered page: total=%d games=%v", page.Total, ids(page.Games))
	}
	rated, err := queryStore.Query(ctx, repo.GameQuery{Sort: repo.GameSortRatingDesc, Limit: math.MaxInt, Offset: 0})
	if err != nil || rated.Total != 3 || len(rated.Games) != 3 || ids(rated.Games)[0] != "a" || ids(rated.Games)[1] != "c" {
		t.Fatalf("unexpected rating order: total=%d games=%v err=%v", rated.Total, ids(rated.Games), err)
	}
}

func TestMemoryGameRepositoryQueryHandlesBoundariesAndCancellation(t *testing.T) {
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	if err := store.Save(ctx, newQueryGame(t, "one", "One", "", "", nil, 1, 1)); err != nil {
		t.Fatal(err)
	}
	queryStore := repo.GameStore(store)
	page, err := queryStore.Query(ctx, repo.GameQuery{Limit: 0, Offset: math.MaxInt})
	if err != nil || page.Total != 1 || len(page.Games) != 0 {
		t.Fatalf("unexpected empty page: page=%+v err=%v", page, err)
	}
	page, err = queryStore.Query(ctx, repo.GameQuery{Limit: math.MaxInt, Offset: 1})
	if err != nil || page.Total != 1 || len(page.Games) != 0 {
		t.Fatalf("unexpected max page: page=%+v err=%v", page, err)
	}
	if _, err := queryStore.Query(ctx, repo.GameQuery{Limit: -1}); !errors.Is(err, pkgErrors.ErrInvalidInput) {
		t.Fatalf("negative limit error = %v", err)
	}
	if _, err := queryStore.Query(ctx, repo.GameQuery{Offset: -1}); !errors.Is(err, pkgErrors.ErrInvalidInput) {
		t.Fatalf("negative offset error = %v", err)
	}
	if _, err := queryStore.Query(ctx, repo.GameQuery{Sort: repo.GameSort("bad")}); !errors.Is(err, pkgErrors.ErrInvalidInput) {
		t.Fatalf("invalid sort error = %v", err)
	}
	if _, err := queryStore.Query(nil, repo.GameQuery{}); !errors.Is(err, pkgErrors.ErrInvalidInput) { //nolint:staticcheck // intentionally exercise the invalid nil-context boundary
		t.Fatalf("nil context error = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := queryStore.Query(canceled, repo.GameQuery{Limit: 1}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled query error = %v", err)
	}
}

func TestMemoryGameQueryRepositoryDoesNotTruncateResults(t *testing.T) {
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	games := make([]*gameAgg.GameAgg, 1001)
	for i := range games {
		games[i] = newQueryGame(t, "game-"+strconv.Itoa(i), "Game", "Acme", "", nil, 0, i)
	}
	if err := store.SaveAll(ctx, games); err != nil {
		t.Fatal(err)
	}
	queries := persistence.NewMemoryGameQueryRepository(store)
	got, err := queries.FindByDeveloper(ctx, "Acme", 2000, 0)
	if err != nil || len(got) != len(games) {
		t.Fatalf("query returned %d games, err=%v", len(got), err)
	}
}

func newQueryGame(t *testing.T, id, name, developer, publisher string, genres []string, rating, age int) *gameAgg.GameAgg {
	t.Helper()
	game, err := gameAgg.NewGameAgg(id, name)
	if err != nil {
		t.Fatal(err)
	}
	game.SetDeveloper(developer)
	game.SetPublisher(publisher)
	game.SetGenres(genres)
	if scoreErr := game.SetMetacriticScore(rating); scoreErr != nil {
		t.Fatal(scoreErr)
	}
	currency := valueObject.USD
	old, err := valueObject.NewPriceHistoryWithTime(20, currency, time.Unix(int64(age), 0))
	if err != nil {
		t.Fatal(err)
	}
	current, err := valueObject.NewPriceHistoryWithTime(10, currency, time.Unix(int64(age)+1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := game.UpdatePrice(old); err != nil {
		t.Fatal(err)
	}
	if err := game.UpdatePrice(current); err != nil {
		t.Fatal(err)
	}
	return game
}

func ids(games []*gameAgg.GameAgg) []string {
	result := make([]string, 0, len(games))
	for _, game := range games {
		result = append(result, game.ID())
	}
	return result
}
