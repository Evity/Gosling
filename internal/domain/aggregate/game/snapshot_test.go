package game

import (
	"testing"
	"time"

	valueObject "GList/internal/domain/value/game"
)

func TestSnapshotCopiesAggregateCollectionsAndEvents(t *testing.T) {
	original, err := NewGameAgg("1", "Test")
	if err != nil {
		t.Fatal(err)
	}
	genres := []string{"RPG"}
	original.SetGenres(genres)
	original.SetTags([]string{"single-player"})
	if releaseErr := original.SetReleaseDate(time.Unix(10, 0)); releaseErr != nil {
		t.Fatal(releaseErr)
	}
	first, err := valueObject.NewPriceHistoryWithTime(60, valueObject.USD, time.Unix(20, 0))
	if err != nil {
		t.Fatal(err)
	}
	second, err := valueObject.NewPriceHistoryWithTime(30, valueObject.USD, time.Unix(30, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := original.UpdatePrice(first); err != nil {
		t.Fatal(err)
	}
	if err := original.UpdatePrice(second); err != nil {
		t.Fatal(err)
	}
	snapshot := original.Snapshot()
	genres[0] = "Action"
	gotGenres := snapshot.Genres()
	gotGenres[0] = "Strategy"
	gotPrices := snapshot.PriceHistories()
	gotPrices[0] = valueObject.PriceHistory{}
	if snapshot.Genres()[0] != "RPG" || snapshot.PriceHistories()[0].GetPrice() != 60 {
		t.Fatal("snapshot collections were not isolated")
	}
	if !snapshot.ReleaseDate().Equal(original.ReleaseDate()) || !snapshot.UpdatedAt().Equal(original.UpdatedAt()) {
		t.Fatal("snapshot scalar values changed")
	}
	if !snapshot.HasEvents() {
		t.Fatal("snapshot did not preserve events")
	}
}

func TestSnapshotNilReceiver(t *testing.T) {
	var original *GameAgg
	if original.Snapshot() != nil {
		t.Fatal("nil snapshot should be nil")
	}
}
