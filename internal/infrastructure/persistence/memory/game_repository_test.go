package persistence_test

import (
	"context"
	"testing"

	gameAgg "GList/internal/domain/aggregate/game"
	persistence "GList/internal/infrastructure/persistence/memory"
)

func TestSaveOwnsIndependentAggregate(t *testing.T) {
	// Given
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	game, err := gameAgg.NewGameAgg("one", "Sample")
	if err != nil {
		t.Fatal(err)
	}
	game.SetDescription("stored")
	if saveErr := store.Save(ctx, game); saveErr != nil {
		t.Fatal(saveErr)
	}

	// When
	game.SetDescription("caller mutation")
	loaded, err := store.FindByID(ctx, "one")
	// Then
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Description() != "stored" {
		t.Fatalf("caller changed repository state to %q", loaded.Description())
	}
}

func TestReadReturnsIndependentAggregate(t *testing.T) {
	// Given
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	game, err := gameAgg.NewGameAgg("one", "Sample")
	if err != nil {
		t.Fatal(err)
	}
	game.SetDescription("stored")
	if saveErr := store.Save(ctx, game); saveErr != nil {
		t.Fatal(saveErr)
	}
	loaded, err := store.FindByID(ctx, "one")
	if err != nil {
		t.Fatal(err)
	}

	// When
	loaded.SetDescription("read mutation")
	again, err := store.FindByID(ctx, "one")
	// Then
	if err != nil {
		t.Fatal(err)
	}
	if again.Description() != "stored" {
		t.Fatalf("reader changed repository state to %q", again.Description())
	}
}
