package game

import (
	"errors"
	"time"
)

// PriceHistory 价格历史值对象（不可变）
type PriceHistory struct {
	price     float64
	currency  Currency
	timestamp time.Time
}

// GetPrice 返回价格
func (p PriceHistory) GetPrice() float64 {
	return p.price
}

// GetCurrency 返回货币类型
func (p PriceHistory) GetCurrency() Currency {
	return p.currency
}

// GetTime 返回时间戳
func (p PriceHistory) GetTime() time.Time {
	return p.timestamp
}

// IsZero 检查是否为零值
func (p PriceHistory) IsZero() bool {
	return p.timestamp.IsZero()
}

// Equals 比较两个价格历史是否相等
func (p PriceHistory) Equals(other PriceHistory) bool {
	return p.price == other.price &&
		p.currency.Equals(other.currency) &&
		p.timestamp.Equal(other.timestamp)
}

// NewPriceHistory 创建价格历史值对象
func NewPriceHistory(price float64, currency Currency) (PriceHistory, error) {
	if price < 0 {
		return PriceHistory{}, errors.New("price must be greater than or equal to 0")
	}
	if currency.IsZero() {
		return PriceHistory{}, errors.New("currency cannot be empty")
	}
	return PriceHistory{
		price:     price,
		currency:  currency,
		timestamp: time.Now(),
	}, nil
}

// NewPriceHistoryWithTime 创建带指定时间的价格历史值对象
func NewPriceHistoryWithTime(price float64, currency Currency, timestamp time.Time) (PriceHistory, error) {
	if price < 0 {
		return PriceHistory{}, errors.New("price must be greater than or equal to 0")
	}
	if currency.IsZero() {
		return PriceHistory{}, errors.New("currency cannot be empty")
	}
	if timestamp.IsZero() {
		return PriceHistory{}, errors.New("timestamp cannot be zero")
	}
	return PriceHistory{
		price:     price,
		currency:  currency,
		timestamp: timestamp,
	}, nil
}

// Add 计算两个价格的和（必须是相同货币）
func (p PriceHistory) Add(other PriceHistory) (PriceHistory, error) {
	if !p.currency.Equals(other.currency) {
		return PriceHistory{}, errors.New("cannot add prices with different currencies")
	}
	return PriceHistory{
		price:     p.price + other.price,
		currency:  p.currency,
		timestamp: time.Now(),
	}, nil
}

// IsDiscounted 检查是否为折扣价（与另一个价格相比）
func (p PriceHistory) IsDiscounted(original PriceHistory) (bool, error) {
	if !p.currency.Equals(original.currency) {
		return false, errors.New("cannot compare prices with different currencies")
	}
	return p.price < original.price, nil
}

// DiscountPercentage 计算折扣百分比
func (p PriceHistory) DiscountPercentage(original PriceHistory) (float64, error) {
	if !p.currency.Equals(original.currency) {
		return 0, errors.New("cannot compare prices with different currencies")
	}
	if original.price == 0 {
		return 0, errors.New("original price cannot be zero")
	}
	return (1 - p.price/original.price) * 100, nil
}
