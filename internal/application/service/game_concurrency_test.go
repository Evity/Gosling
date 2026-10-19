package service_test

import (
	"GList/internal/application/dto"
	"GList/internal/application/service"
	"GList/internal/infrastructure/client"
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	gameAgg "GList/internal/domain/aggregate/game"

	persistence "GList/internal/infrastructure/persistence/memory"
	pkgErrors "GList/pkg/errors"
)

type recordingPublisher struct {
	mu     sync.Mutex
	events []gameAgg.DomainEvent
}

func (p *recordingPublisher) Publish(_ context.Context, events []gameAgg.DomainEvent) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, events...)
	return nil
}

func TestConcurrentPriceUpdatesPreserveHistoryAndEvents(t *testing.T) {
	// Given
	ctx := context.Background()
	store := persistence.NewMemoryGameRepository()
	publisher := &recordingPublisher{}
	svc := service.NewGameService(store, client.NewNoopSteamClient(), publisher)
	if _, err := svc.CreateGame(ctx, &dto.GameCreateRequest{ID: "one", Name: "Sample"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateGamePrice(ctx, "one", &dto.PriceUpdateRequest{Price: 100, Currency: "USD"}); err != nil {
		t.Fatal(err)
	}
	const writes = 48
	start := make(chan struct{})
	errCh := make(chan error, writes+1)
	var wg sync.WaitGroup

	// When
	for i := range writes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := svc.UpdateGamePrice(ctx, "one", &dto.PriceUpdateRequest{Price: float64(i + 1), Currency: "USD"})
			if err != nil {
				errCh <- err
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for range writes * 2 {
			if _, err := svc.GetGameByID(ctx, "one"); err != nil {
				errCh <- err
				return
			}
		}
	}()
	close(start)
	wg.Wait()
	close(errCh)

	// Then
	for err := range errCh {
		t.Fatal(err)
	}
	game, err := store.FindByID(ctx, "one")
	if err != nil {
		t.Fatal(err)
	}
	if len(game.PriceHistories()) != writes+1 || game.HasEvents() {
		t.Fatalf("history=%d pending=%v; want %d history and no persisted events", len(game.PriceHistories()), game.HasEvents(), writes+1)
	}
	if len(publisher.events) != writes {
		t.Fatalf("published=%d; want %d", len(publisher.events), writes)
	}
	for _, event := range publisher.events {
		if event.AggregateID() != "one" || event.EventName() != "game.price_changed" {
			t.Fatalf("unexpected event: %+v", event)
		}
	}
}

func TestConcurrentCreateHasOneWinner(t *testing.T) {
	// Given
	svc, _ := newGameService()
	var wins atomic.Int32
	var duplicates atomic.Int32
	var wg sync.WaitGroup
	errCh := make(chan error, 24)
	start := make(chan struct{})

	// When
	for i := range 24 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := svc.CreateGame(context.Background(), &dto.GameCreateRequest{ID: "same", Name: fmt.Sprintf("Game %d", i)})
			switch {
			case err == nil:
				wins.Add(1)
			case pkgErrors.Is(err, pkgErrors.ErrDuplicateGame):
				duplicates.Add(1)
			default:
				errCh <- err
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errCh)

	// Then
	for err := range errCh {
		t.Fatal(err)
	}
	if wins.Load() != 1 || duplicates.Load() != 23 {
		t.Fatalf("wins=%d duplicates=%d; want 1,23", wins.Load(), duplicates.Load())
	}
}

func TestConcurrentFieldUpdatesPreserveBothChanges(t *testing.T) {
	// Given
	svc, _ := newGameService()
	ctx := context.Background()
	if _, err := svc.CreateGame(ctx, &dto.GameCreateRequest{ID: "one", Name: "Sample"}); err != nil {
		t.Fatal(err)
	}
	description, developer := "new description", "new developer"
	requests := []*dto.GameUpdateRequest{{Description: &description}, {Developer: &developer}}
	errCh := make(chan error, len(requests))
	start := make(chan struct{})
	var wg sync.WaitGroup

	// When
	for _, req := range requests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := svc.UpdateGame(ctx, "one", req)
			errCh <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errCh)

	// Then
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	game, err := svc.GetGameByID(ctx, "one")
	if err != nil {
		t.Fatal(err)
	}
	if game.Description != description || game.Developer != developer {
		t.Fatalf("lost concurrent field update: %+v", game)
	}
}
