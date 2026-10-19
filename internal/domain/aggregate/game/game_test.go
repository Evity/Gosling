package game

import (
	"testing"
	"time"

	valueObject "GList/internal/domain/value/game"
)

func TestNewGameAgg(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		gameName string
		wantErr  bool
		errMsg   string
	}{
		// 正常情况
		{"valid game", "123", "Test Game", false, ""},
		{"valid game with long name", "456", "A Very Long Game Name That Should Still Be Valid", false, ""},

		// 边界条件
		{"empty id", "", "Test Game", true, "game id cannot be empty"},
		{"empty name", "123", "", true, "game name cannot be empty"},
		{"both empty", "", "", true, "game id cannot be empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewGameAgg(tt.id, tt.gameName)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewGameAgg() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err.Error() != tt.errMsg {
					t.Errorf("error message = %v, want %v", err.Error(), tt.errMsg)
				}
				return
			}
			if got.ID() != tt.id {
				t.Errorf("ID() = %v, want %v", got.ID(), tt.id)
			}
			if got.Name() != tt.gameName {
				t.Errorf("Name() = %v, want %v", got.Name(), tt.gameName)
			}
		})
	}
}

func TestGameAgg_SetMetacriticScore(t *testing.T) {
	game := mustNewGame("1", "Test")

	tests := []struct {
		name    string
		score   int
		wantErr bool
	}{
		{"valid score 0", 0, false},
		{"valid score 50", 50, false},
		{"valid score 100", 100, false},
		{"invalid negative", -1, true},
		{"invalid over 100", 101, true},
		{"boundary -1", -1, true},
		{"boundary 101", 101, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := game.SetMetacriticScore(tt.score)
			if (err != nil) != tt.wantErr {
				t.Errorf("SetMetacriticScore() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && game.MetacriticScore() != tt.score {
				t.Errorf("MetacriticScore() = %v, want %v", game.MetacriticScore(), tt.score)
			}
		})
	}
}

func TestGameAgg_SetOpenCriticScore(t *testing.T) {
	game := mustNewGame("1", "Test")

	tests := []struct {
		name    string
		score   int
		wantErr bool
	}{
		{"valid score 0", 0, false},
		{"valid score 85", 85, false},
		{"valid score 100", 100, false},
		{"invalid negative", -1, true},
		{"invalid over 100", 101, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := game.SetOpenCriticScore(tt.score)
			if (err != nil) != tt.wantErr {
				t.Errorf("SetOpenCriticScore() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGameAgg_SetReleaseDate(t *testing.T) {
	game := mustNewGame("1", "Test")

	tests := []struct {
		name    string
		date    time.Time
		wantErr bool
	}{
		{"past date", time.Now().AddDate(-1, 0, 0), false},
		{"current date", time.Now(), false},
		{"near future", time.Now().AddDate(1, 0, 0), false},
		{"far future (invalid)", time.Now().AddDate(11, 0, 0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := game.SetReleaseDate(tt.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("SetReleaseDate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGameAgg_UpdatePrice(t *testing.T) {
	tests := []struct {
		name    string
		price   valueObject.PriceHistory
		wantErr bool
	}{
		{
			name:    "valid price",
			price:   mustNewPriceHistory(59.99, valueObject.USD),
			wantErr: false,
		},
		{
			name:    "zero price (free game)",
			price:   mustNewPriceHistory(0, valueObject.USD),
			wantErr: false,
		},
		{
			name:    "zero value price object",
			price:   valueObject.PriceHistory{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := mustNewGame("1", "Test")
			err := game.UpdatePrice(tt.price)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdatePrice() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if game.CurrentPrice() != tt.price {
					t.Errorf("CurrentPrice() not updated correctly")
				}
				if len(game.PriceHistories()) != 1 {
					t.Errorf("PriceHistories() should have 1 entry, got %d", len(game.PriceHistories()))
				}
			}
		})
	}
}

func TestGameAgg_UpdatePrice_Events(t *testing.T) {
	game := mustNewGame("1", "Test")

	// 第一次设置价格不产生事件
	price1 := mustNewPriceHistory(60, valueObject.USD)
	mustUpdatePrice(game, price1)
	events := game.PullEvents()
	if len(events) != 0 {
		t.Errorf("First price update should not produce events, got %d", len(events))
	}

	// 第二次更新价格产生事件
	price2 := mustNewPriceHistory(30, valueObject.USD)
	mustUpdatePrice(game, price2)
	events = game.PullEvents()
	if len(events) != 1 {
		t.Errorf("Second price update should produce 1 event, got %d", len(events))
	}

	// 验证事件内容
	if len(events) > 0 {
		e, ok := events[0].(PriceChangedEvent)
		if !ok {
			t.Errorf("Event should be PriceChangedEvent")
		}
		if e.OldPrice != 60 || e.NewPrice != 30 {
			t.Errorf("Event prices incorrect: old=%v, new=%v", e.OldPrice, e.NewPrice)
		}
		if e.GameID != "1" {
			t.Errorf("Event GameID = %v, want 1", e.GameID)
		}
	}

	// PullEvents 应该清空事件
	events = game.PullEvents()
	if len(events) != 0 {
		t.Errorf("PullEvents should clear events, got %d", len(events))
	}
}

func TestGameAgg_IsOnSale(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*GameAgg)
		want  bool
	}{
		{
			name:  "no price history",
			setup: func(g *GameAgg) {},
			want:  false,
		},
		{
			name: "single price",
			setup: func(g *GameAgg) {
				mustUpdatePrice(g, mustNewPriceHistory(60, valueObject.USD))
			},
			want: false,
		},
		{
			name: "on sale",
			setup: func(g *GameAgg) {
				mustUpdatePrice(g, mustNewPriceHistory(60, valueObject.USD))
				mustUpdatePrice(g, mustNewPriceHistory(30, valueObject.USD))
			},
			want: true,
		},
		{
			name: "price increased",
			setup: func(g *GameAgg) {
				mustUpdatePrice(g, mustNewPriceHistory(30, valueObject.USD))
				mustUpdatePrice(g, mustNewPriceHistory(60, valueObject.USD))
			},
			want: false,
		},
		{
			name: "same price",
			setup: func(g *GameAgg) {
				mustUpdatePrice(g, mustNewPriceHistory(60, valueObject.USD))
				mustUpdatePrice(g, mustNewPriceHistory(60, valueObject.USD))
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := mustNewGame("1", "Test")
			tt.setup(game)
			if got := game.IsOnSale(); got != tt.want {
				t.Errorf("IsOnSale() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGameAgg_Setters(t *testing.T) {
	game := mustNewGame("1", "Test")
	originalTime := game.UpdatedAt()

	// 等待一小段时间确保 updatedAt 会变化
	time.Sleep(time.Millisecond)

	game.SetDescription("New description")
	if game.Description() != "New description" {
		t.Errorf("SetDescription failed")
	}
	if !game.UpdatedAt().After(originalTime) {
		t.Errorf("UpdatedAt should be updated after SetDescription")
	}

	game.SetDeveloper("Developer Inc")
	if game.Developer() != "Developer Inc" {
		t.Errorf("SetDeveloper failed")
	}

	game.SetPublisher("Publisher Co")
	if game.Publisher() != "Publisher Co" {
		t.Errorf("SetPublisher failed")
	}

	genres := []string{"Action", "RPG"}
	game.SetGenres(genres)
	if len(game.Genres()) != 2 {
		t.Errorf("SetGenres failed")
	}

	tags := []string{"Singleplayer", "Open World"}
	game.SetTags(tags)
	if len(game.Tags()) != 2 {
		t.Errorf("SetTags failed")
	}
}

func TestGameAgg_HasEvents(t *testing.T) {
	game := mustNewGame("1", "Test")

	if game.HasEvents() {
		t.Errorf("New game should not have events")
	}

	mustUpdatePrice(game, mustNewPriceHistory(60, valueObject.USD))
	mustUpdatePrice(game, mustNewPriceHistory(30, valueObject.USD))

	if !game.HasEvents() {
		t.Errorf("Game should have events after price change")
	}

	game.PullEvents()

	if game.HasEvents() {
		t.Errorf("Game should not have events after PullEvents")
	}
}

func TestPriceChangedEvent(t *testing.T) {
	event := PriceChangedEvent{
		GameID:    "123",
		OldPrice:  60,
		NewPrice:  30,
		ChangedAt: time.Now(),
	}

	if event.EventName() != "game.price_changed" {
		t.Errorf("EventName() = %v, want game.price_changed", event.EventName())
	}

	if event.AggregateID() != "123" {
		t.Errorf("AggregateID() = %v, want 123", event.AggregateID())
	}

	if event.OccurredAt().IsZero() {
		t.Errorf("OccurredAt() should not be zero")
	}
}

// 辅助函数
func mustNewGame(id, name string) *GameAgg {
	g, err := NewGameAgg(id, name)
	if err != nil {
		panic(err)
	}
	return g
}

func mustNewPriceHistory(price float64, currency valueObject.Currency) valueObject.PriceHistory {
	p, err := valueObject.NewPriceHistory(price, currency)
	if err != nil {
		panic(err)
	}
	return p
}

func mustUpdatePrice(g *GameAgg, price valueObject.PriceHistory) {
	if err := g.UpdatePrice(price); err != nil {
		panic(err)
	}
}
