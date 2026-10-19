package persistence_test

import (
	"GList/internal/domain/repo"
	"context"
	"errors"
	"sync"
	"testing"

	gameAgg "GList/internal/domain/aggregate/game"

	valueObject "GList/internal/domain/value/game"
	persistence "GList/internal/infrastructure/persistence/memory"
)

func TestMemoryGameStoreMutateRollsBackAndDoesNotReplayEvents(t *testing.T) {
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	game := mutationGame(t, "1")
	if err := store.Save(ctx, game); err != nil {
		t.Fatal(err)
	}
	wantErr := errors.New("reject")
	if _, err := store.Mutate(ctx, "1", func(current *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		if updateErr := current.UpdatePrice(price(t, 20)); updateErr != nil {
			return nil, updateErr
		}
		return current, wantErr
	}); !errors.Is(err, wantErr) {
		t.Fatalf("Mutate error = %v", err)
	}
	got, err := store.FindByID(ctx, "1")
	if err != nil || len(got.PriceHistories()) != 1 || got.HasEvents() {
		t.Fatalf("rollback changed stored aggregate: game=%v err=%v", got, err)
	}
	result, err := store.Mutate(ctx, "1", func(current *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		if updateErr := current.UpdatePrice(price(t, 20)); updateErr != nil {
			return nil, updateErr
		}
		return current, nil
	})
	if err != nil || len(result.Events) != 1 || result.Game.HasEvents() {
		t.Fatalf("unexpected mutation result: %+v err=%v", result, err)
	}
	again, err := store.Mutate(ctx, "1", func(current *gameAgg.GameAgg) (*gameAgg.GameAgg, error) { return current, nil })
	if err != nil || len(again.Events) != 0 {
		t.Fatalf("event was replayed: %+v err=%v", again, err)
	}
}

func TestMemoryGameStoreMutateValidatesCancellationAndID(t *testing.T) {
	store := persistence.NewMemoryGameRepository()
	ctx := context.Background()
	if err := store.Save(ctx, mutationGame(t, "1")); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.Mutate(canceled, "1", func(current *gameAgg.GameAgg) (*gameAgg.GameAgg, error) { return current, nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled mutation error = %v", err)
	}
	if _, err := store.Mutate(ctx, "1", func(current *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
		other := mutationGame(t, "2")
		return other, nil
	}); err == nil {
		t.Fatal("ID mismatch should fail")
	}
}

func TestMemoryGameStoreMutateConcurrentUpdatesKeepHistory(t *testing.T) {
	store := persistence.NewMemoryGameRepository()
	ctx := context.Background()
	if err := store.Save(ctx, mutationGame(t, "1")); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	errorsCh := make(chan error, 20)
	for i := 0; i < 20; i++ {
		newPrice := price(t, float64(i+2))
		group.Add(1)
		go func() {
			defer group.Done()
			_, mutationErr := store.Mutate(ctx, "1", func(current *gameAgg.GameAgg) (*gameAgg.GameAgg, error) {
				return current, current.UpdatePrice(newPrice)
			})
			if mutationErr != nil {
				errorsCh <- mutationErr
			}
		}()
	}
	group.Wait()
	close(errorsCh)
	for mutationErr := range errorsCh {
		t.Fatal(mutationErr)
	}
	got, err := store.FindByID(ctx, "1")
	if err != nil || len(got.PriceHistories()) != 21 {
		t.Fatalf("concurrent updates lost history: count=%d err=%v", len(got.PriceHistories()), err)
	}
}

func mutationGame(t *testing.T, id string) *gameAgg.GameAgg {
	t.Helper()
	game, err := gameAgg.NewGameAgg(id, "Game")
	if err != nil {
		t.Fatal(err)
	}
	if err := game.UpdatePrice(price(t, 40)); err != nil {
		t.Fatal(err)
	}
	return game
}

func price(t *testing.T, amount float64) valueObject.PriceHistory {
	t.Helper()
	value, err := valueObject.NewPriceHistory(amount, valueObject.USD)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

var _ repo.GameStore = persistence.NewMemoryGameRepository()
