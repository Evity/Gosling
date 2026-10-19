package gamefile

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	gameAgg "GList/internal/domain/aggregate/game"
)

func TestStore_Transact_PersistsModeSeparatedCatalogs(t *testing.T) {
	directory := t.TempDir()
	demo, err := New(directory, gameAgg.CatalogModeDemo)
	if err != nil {
		t.Fatal(err)
	}
	live, err := New(directory, gameAgg.CatalogModeLive)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = demo.Transact(context.Background(), func(state *gameAgg.CatalogState) error {
		state.Games["game_demo"] = gameAgg.CatalogGame{ID: "game_demo", Name: "Demo title", ContentKind: gameAgg.GameContentBase, Revision: 1}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err = live.Close(); err != nil {
		t.Fatal(err)
	}
	if err = demo.Close(); err != nil {
		t.Fatal(err)
	}

	demo, err = New(directory, gameAgg.CatalogModeDemo)
	if err != nil {
		t.Fatal(err)
	}
	closeStoreAtTestEnd(t, demo)
	live, err = New(directory, gameAgg.CatalogModeLive)
	if err != nil {
		t.Fatal(err)
	}
	closeStoreAtTestEnd(t, live)
	demoState, err := demo.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	liveState, err := live.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := demoState.Games["game_demo"]; !ok || len(liveState.Games) != 0 {
		t.Fatalf("Demo and Live data were not isolated: demo=%v live=%v", demoState.Games, liveState.Games)
	}
}

func TestStore_New_RejectsSecondWriter(t *testing.T) {
	directory := t.TempDir()
	first, err := New(directory, gameAgg.CatalogModeDemo)
	if err != nil {
		t.Fatal(err)
	}
	closeStoreAtTestEnd(t, first)

	second, err := New(directory, gameAgg.CatalogModeDemo)
	if second != nil {
		if closeErr := second.Close(); closeErr != nil {
			t.Fatalf("close second store: %v", closeErr)
		}
	}
	if !errors.Is(err, ErrStoreLocked) {
		t.Fatalf("second writer error = %v, want %v", err, ErrStoreLocked)
	}
}

func TestStore_New_RejectsCorruptFileWithoutReplacingIt(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "game-catalog-demo.json")
	contents := []byte("{not-json")
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}

	store, err := New(directory, gameAgg.CatalogModeDemo)
	if store != nil {
		if closeErr := store.Close(); closeErr != nil {
			t.Fatalf("close invalid store: %v", closeErr)
		}
	}
	if err == nil {
		t.Fatal("expected corrupt file to fail initialization")
	}
	actual, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(actual) != string(contents) {
		t.Fatal("corrupt data was replaced during startup")
	}
}

func TestStore_Transact_DoesNotPublishFailedCommit(t *testing.T) {
	store, err := New(t.TempDir(), gameAgg.CatalogModeDemo)
	if err != nil {
		t.Fatal(err)
	}
	closeStoreAtTestEnd(t, store)
	store.path = filepath.Join(filepath.Dir(store.path), "missing", filepath.Base(store.path))

	_, err = store.Transact(context.Background(), func(state *gameAgg.CatalogState) error {
		state.Games["game_demo"] = gameAgg.CatalogGame{ID: "game_demo", Name: "Demo title", ContentKind: gameAgg.GameContentBase, Revision: 1}
		return nil
	})
	if err == nil {
		t.Fatal("expected file commit to fail")
	}
	state, snapshotErr := store.Snapshot(context.Background())
	if snapshotErr != nil {
		t.Fatal(snapshotErr)
	}
	if state.Revision != 0 || len(state.Games) != 0 {
		t.Fatalf("failed state leaked into memory: %#v", state)
	}
}

func TestStore_Save_PersistsLegacyGameContract(t *testing.T) {
	directory := t.TempDir()
	store, err := New(directory, gameAgg.CatalogModeDemo)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := gameAgg.NewGameAgg("legacy-42", "Old API title")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Save(context.Background(), legacy); err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = New(directory, gameAgg.CatalogModeDemo)
	if err != nil {
		t.Fatal(err)
	}
	closeStoreAtTestEnd(t, store)
	loaded, err := store.FindByID(context.Background(), legacy.ID())
	if err != nil {
		t.Fatal(err)
	}
	if loaded == nil || loaded.Name() != legacy.Name() {
		t.Fatalf("legacy API record was not restored: %#v", loaded)
	}
}

func closeStoreAtTestEnd(t *testing.T, store *Store) {
	t.Helper()
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close game catalog store: %v", err)
		}
	})
}
