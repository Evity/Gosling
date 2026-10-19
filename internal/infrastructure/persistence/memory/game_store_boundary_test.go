package persistence_test

import (
	"GList/internal/domain/repo"
	"context"
	"errors"
	"testing"

	gameAgg "GList/internal/domain/aggregate/game"

	persistence "GList/internal/infrastructure/persistence/memory"
	pkgErrors "GList/pkg/errors"
)

func TestSaveAllAndBatchReadIsolateAggregates(t *testing.T) {
	// Given
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	input := mutationGame(t, "one")
	input.SetDescription("original")
	if updateErr := input.UpdatePrice(price(t, 20)); updateErr != nil {
		t.Fatal(updateErr)
	}
	if saveErr := store.SaveAll(ctx, []*gameAgg.GameAgg{input, nil}); saveErr != nil {
		t.Fatal(saveErr)
	}

	// When
	input.SetDescription("external")
	loaded, err := store.FindByIDs(ctx, []string{"missing", "one"})

	// Then
	if err != nil || len(loaded) != 1 || loaded[0].Description() != "original" {
		t.Fatalf("batch state aliases input: %+v err=%v", loaded, err)
	}
	if !input.HasEvents() || input.CurrentPrice().GetPrice() != 20 {
		t.Fatal("saving changed the caller's price or event queue")
	}
}

func TestLegacyExistsAndDeletePreserveRepositoryContract(t *testing.T) {
	// Given
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	if err := store.Save(ctx, mutationGame(t, "one")); err != nil {
		t.Fatal(err)
	}
	if exists, err := store.Exists(ctx, "one"); err != nil || !exists {
		t.Fatalf("saved game exists=%v err=%v", exists, err)
	}

	// When
	err := store.Delete(ctx, "one")
	// Then
	if err != nil {
		t.Fatal(err)
	}
	if exists, existsErr := store.Exists(ctx, "one"); existsErr != nil || exists {
		t.Fatalf("deleted game exists=%v err=%v", exists, existsErr)
	}
}

func TestMutationCancellationAfterCallbackRollsBack(t *testing.T) {
	// Given
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	input := mutationGame(t, "one")
	if err := store.Save(ctx, input); err != nil {
		t.Fatal(err)
	}
	mutationCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// When
	_, err := store.Mutate(mutationCtx, "one", func(game *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		game.SetDescription("must not commit")
		cancel()
		return game, nil
	})

	// Then
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled callback error=%v", err)
	}
	loaded, findErr := store.FindByID(ctx, "one")
	if findErr != nil || loaded.Description() != input.Description() || !loaded.UpdatedAt().Equal(input.UpdatedAt()) {
		t.Fatalf("canceled mutation committed state: %+v err=%v", loaded, findErr)
	}
}

func TestMutationResultAndCallbackDoNotAliasStorage(t *testing.T) {
	// Given
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	var callbackGame *gameAgg.GameAgg
	result, err := store.Mutate(ctx, "one", func(*gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		callbackGame = mutationGame(t, "one")
		callbackGame.SetDescription("committed")
		return callbackGame, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// When
	callbackGame.SetDescription("callback-owned")
	result.Game.SetDescription("result-owned")

	// Then
	loaded, findErr := store.FindByID(ctx, "one")
	if findErr != nil || loaded.Description() != "committed" {
		t.Fatalf("result or callback changed storage: %+v err=%v", loaded, findErr)
	}
}

func TestRepositoryRejectsInvalidMutationAndCancelledAccess(t *testing.T) {
	store := persistence.NewMemoryGameRepository()
	ctx := context.Background()
	if err := store.Save(ctx, nil); !errors.Is(err, pkgErrors.ErrInvalidInput) {
		t.Fatalf("nil save error=%v", err)
	}
	if err := store.Save(ctx, &gameAgg.GameAgg{}); !errors.Is(err, pkgErrors.ErrInvalidGameID) {
		t.Fatalf("zero aggregate error=%v", err)
	}
	if err := store.SaveAll(ctx, []*gameAgg.GameAgg{{}}); !errors.Is(err, pkgErrors.ErrInvalidGameID) {
		t.Fatalf("zero batch aggregate error=%v", err)
	}
	if _, err := store.Mutate(ctx, "", func(game *gameAgg.GameAgg) (*gameAgg.GameAgg, error) { return game, nil }); !errors.Is(err, pkgErrors.ErrInvalidGameID) {
		t.Fatalf("empty ID mutation error=%v", err)
	}
	if _, err := store.Mutate(ctx, "one", nil); !errors.Is(err, pkgErrors.ErrInvalidInput) {
		t.Fatalf("nil callback error=%v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	cases := []struct {
		name string
		call func() error
	}{
		{"find", func() error { _, err := store.FindByID(canceled, "one"); return err }},
		{"batch", func() error { _, err := store.FindByIDs(canceled, nil); return err }},
		{"save", func() error { return store.Save(canceled, mutationGame(t, "one")) }},
		{"save-all", func() error { return store.SaveAll(canceled, nil) }},
		{"exists", func() error { _, err := store.Exists(canceled, "one"); return err }},
		{"delete", func() error { return store.Delete(canceled, "one") }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled repository access error=%v", err)
			}
		})
	}
}

func TestLegacyQueriesApplyEachFilter(t *testing.T) {
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	game := newQueryGame(t, "one", "Sample", "Acme", "Pub", []string{"Action"}, 80, 1)
	if err := store.Save(ctx, game); err != nil {
		t.Fatal(err)
	}
	other := newQueryGame(t, "two", "Other", "Else", "OtherPub", []string{"RPG"}, 20, 2)
	if updateErr := other.UpdatePrice(price(t, 40)); updateErr != nil {
		t.Fatal(updateErr)
	}
	if saveErr := store.Save(ctx, other); saveErr != nil {
		t.Fatal(saveErr)
	}
	queries := persistence.NewMemoryGameQueryRepository(store)
	cases := []struct {
		name string
		want string
		call func() ([]*gameAgg.GameAgg, error)
	}{
		{"publisher", "one", func() ([]*gameAgg.GameAgg, error) { return queries.FindByPublisher(ctx, "Pub", 10, 0) }},
		{"genre", "one", func() ([]*gameAgg.GameAgg, error) { return queries.FindByGenre(ctx, "Action", 10, 0) }},
		{"price", "one", func() ([]*gameAgg.GameAgg, error) { return queries.FindByPriceRange(ctx, 5, 15, 10, 0) }},
		{"sale", "one", func() ([]*gameAgg.GameAgg, error) { return queries.FindOnSale(ctx, 10, 0) }},
		{"rating", "one", func() ([]*gameAgg.GameAgg, error) { return queries.FindTopRated(ctx, 1) }},
		{"recent", "two", func() ([]*gameAgg.GameAgg, error) { return queries.FindRecentlyUpdated(ctx, 1) }},
		{"search", "one", func() ([]*gameAgg.GameAgg, error) {
			page, err := store.Query(ctx, repo.GameQuery{Text: "sample", Limit: 10})
			return page.Games, err
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			games, err := tt.call()
			if err != nil || len(games) != 1 || games[0].ID() != tt.want {
				t.Fatalf("filtered query=%+v err=%v", games, err)
			}
		})
	}
}
