package game

import (
	"math"
	"testing"
	"time"
)

func TestPriceHistory_GetPrice(t *testing.T) {
	tests := []struct {
		name  string
		price float64
	}{
		{"Zero price", 0},
		{"Normal price", 59.99},
		{"Max float", math.MaxFloat64},
		{"Small price", 0.01},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := NewPriceHistory(tt.price, USD)
			if err != nil {
				t.Fatalf("NewPriceHistory() error = %v", err)
			}
			if got := p.GetPrice(); got != tt.price {
				t.Errorf("GetPrice() = %v, want %v", got, tt.price)
			}
		})
	}
}

func TestPriceHistory_GetCurrency(t *testing.T) {
	p, err := NewPriceHistory(10, USD)
	if err != nil {
		t.Fatalf("NewPriceHistory() error = %v", err)
	}
	if got := p.GetCurrency(); !got.Equals(USD) {
		t.Errorf("GetCurrency() = %v, want %v", got, USD)
	}
}

func TestPriceHistory_GetTime(t *testing.T) {
	before := time.Now()
	p, err := NewPriceHistory(10, USD)
	if err != nil {
		t.Fatalf("NewPriceHistory() error = %v", err)
	}
	after := time.Now()

	got := p.GetTime()
	if got.Before(before) || got.After(after) {
		t.Errorf("GetTime() = %v, should be between %v and %v", got, before, after)
	}
}

func TestPriceHistory_IsZero(t *testing.T) {
	tests := []struct {
		name string
		p    PriceHistory
		want bool
	}{
		{"Non-zero", mustNewPriceHistory(10, USD), false},
		{"Zero value", PriceHistory{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewPriceHistory(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		currency Currency
		wantErr  bool
		errMsg   string
	}{
		// 正常情况
		{"valid price", 99.99, USD, false, ""},
		{"zero price (free game)", 0, USD, false, ""},
		{"CNY currency", 100, CNY, false, ""},

		// 边界条件
		{"negative price", -1, USD, true, "price must be greater than or equal to 0"},
		{"negative small price", -0.01, USD, true, "price must be greater than or equal to 0"},
		{"max float price", math.MaxFloat64, USD, false, ""},
		{"min positive price", 0.01, USD, false, ""},

		// 异常情况
		{"empty currency", 10, Currency{}, true, "currency cannot be empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPriceHistory(tt.price, tt.currency)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewPriceHistory() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err.Error() != tt.errMsg {
					t.Errorf("error message = %v, want %v", err.Error(), tt.errMsg)
				}
				return
			}
			if got.GetPrice() != tt.price {
				t.Errorf("price = %v, want %v", got.GetPrice(), tt.price)
			}
			if !got.GetCurrency().Equals(tt.currency) {
				t.Errorf("currency = %v, want %v", got.GetCurrency(), tt.currency)
			}
		})
	}
}

func TestNewPriceHistoryWithTime(t *testing.T) {
	validTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		price     float64
		currency  Currency
		timestamp time.Time
		wantErr   bool
	}{
		{"valid", 99.99, USD, validTime, false},
		{"negative price", -1, USD, validTime, true},
		{"empty currency", 10, Currency{}, validTime, true},
		{"zero timestamp", 10, USD, time.Time{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPriceHistoryWithTime(tt.price, tt.currency, tt.timestamp)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewPriceHistoryWithTime() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if !got.GetTime().Equal(tt.timestamp) {
					t.Errorf("timestamp = %v, want %v", got.GetTime(), tt.timestamp)
				}
			}
		})
	}
}

func TestPriceHistory_Add(t *testing.T) {
	tests := []struct {
		name    string
		p1      PriceHistory
		p2      PriceHistory
		want    float64
		wantErr bool
	}{
		{
			name:    "same currency",
			p1:      mustNewPriceHistory(10, USD),
			p2:      mustNewPriceHistory(20, USD),
			want:    30,
			wantErr: false,
		},
		{
			name:    "different currency",
			p1:      mustNewPriceHistory(10, USD),
			p2:      mustNewPriceHistory(20, CNY),
			wantErr: true,
		},
		{
			name:    "add zero",
			p1:      mustNewPriceHistory(10, USD),
			p2:      mustNewPriceHistory(0, USD),
			want:    10,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.p1.Add(tt.p2)
			if (err != nil) != tt.wantErr {
				t.Errorf("Add() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.GetPrice() != tt.want {
				t.Errorf("Add() price = %v, want %v", got.GetPrice(), tt.want)
			}
		})
	}
}

func TestPriceHistory_Equals(t *testing.T) {
	ts := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	p1 := mustNewPriceHistoryWithTime(10, USD, ts)
	p2 := mustNewPriceHistoryWithTime(10, USD, ts)
	p3 := mustNewPriceHistoryWithTime(20, USD, ts)
	p4 := mustNewPriceHistoryWithTime(10, CNY, ts)

	tests := []struct {
		name string
		p1   PriceHistory
		p2   PriceHistory
		want bool
	}{
		{"equal", p1, p2, true},
		{"different price", p1, p3, false},
		{"different currency", p1, p4, false},
		{"zero values", PriceHistory{}, PriceHistory{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p1.Equals(tt.p2); got != tt.want {
				t.Errorf("Equals() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPriceHistory_IsDiscounted(t *testing.T) {
	tests := []struct {
		name     string
		current  PriceHistory
		original PriceHistory
		want     bool
		wantErr  bool
	}{
		{
			name:     "discounted",
			current:  mustNewPriceHistory(30, USD),
			original: mustNewPriceHistory(60, USD),
			want:     true,
			wantErr:  false,
		},
		{
			name:     "not discounted",
			current:  mustNewPriceHistory(60, USD),
			original: mustNewPriceHistory(60, USD),
			want:     false,
			wantErr:  false,
		},
		{
			name:     "price increased",
			current:  mustNewPriceHistory(70, USD),
			original: mustNewPriceHistory(60, USD),
			want:     false,
			wantErr:  false,
		},
		{
			name:     "different currency",
			current:  mustNewPriceHistory(30, USD),
			original: mustNewPriceHistory(60, CNY),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.current.IsDiscounted(tt.original)
			if (err != nil) != tt.wantErr {
				t.Errorf("IsDiscounted() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("IsDiscounted() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPriceHistory_DiscountPercentage(t *testing.T) {
	tests := []struct {
		name     string
		current  PriceHistory
		original PriceHistory
		want     float64
		wantErr  bool
	}{
		{
			name:     "50% discount",
			current:  mustNewPriceHistory(30, USD),
			original: mustNewPriceHistory(60, USD),
			want:     50,
			wantErr:  false,
		},
		{
			name:     "no discount",
			current:  mustNewPriceHistory(60, USD),
			original: mustNewPriceHistory(60, USD),
			want:     0,
			wantErr:  false,
		},
		{
			name:     "100% discount (free)",
			current:  mustNewPriceHistory(0, USD),
			original: mustNewPriceHistory(60, USD),
			want:     100,
			wantErr:  false,
		},
		{
			name:     "price increased (-50%)",
			current:  mustNewPriceHistory(90, USD),
			original: mustNewPriceHistory(60, USD),
			want:     -50,
			wantErr:  false,
		},
		{
			name:     "different currency",
			current:  mustNewPriceHistory(30, USD),
			original: mustNewPriceHistory(60, CNY),
			wantErr:  true,
		},
		{
			name:     "original price zero",
			current:  mustNewPriceHistory(30, USD),
			original: mustNewPriceHistory(0, USD),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.current.DiscountPercentage(tt.original)
			if (err != nil) != tt.wantErr {
				t.Errorf("DiscountPercentage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("DiscountPercentage() = %v, want %v", got, tt.want)
			}
		})
	}
}

// 辅助函数
func mustNewPriceHistory(price float64, currency Currency) PriceHistory {
	p, err := NewPriceHistory(price, currency)
	if err != nil {
		panic(err)
	}
	return p
}

func mustNewPriceHistoryWithTime(price float64, currency Currency, timestamp time.Time) PriceHistory {
	p, err := NewPriceHistoryWithTime(price, currency, timestamp)
	if err != nil {
		panic(err)
	}
	return p
}
