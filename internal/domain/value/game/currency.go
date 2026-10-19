package game

import "errors"

// Currency 货币值对象（不可变）
type Currency struct {
	code   string
	name   string
	symbol string
}

// 预定义货币常量
var (
	USD = Currency{code: currencyCodeUSD, name: "US Dollar", symbol: "$"}
	CNY = Currency{code: currencyCodeCNY, name: "Chinese Yuan", symbol: "¥"}
	EUR = Currency{code: currencyCodeEUR, name: "Euro", symbol: "€"}
	GBP = Currency{code: currencyCodeGBP, name: "British Pound", symbol: "£"}
	JPY = Currency{code: currencyCodeJPY, name: "Japanese Yen", symbol: "¥"}
)

// 货币代码
const (
	currencyCodeUSD = "USD"
	currencyCodeCNY = "CNY"
	currencyCodeEUR = "EUR"
	currencyCodeGBP = "GBP"
	currencyCodeJPY = "JPY"
)

// 货币映射
var currencyMap = map[string]Currency{
	currencyCodeUSD: USD,
	currencyCodeCNY: CNY,
	currencyCodeEUR: EUR,
	currencyCodeGBP: GBP,
	currencyCodeJPY: JPY,
}

// Code 返回货币代码
func (c Currency) Code() string {
	return c.code
}

// Name 返回货币名称
func (c Currency) Name() string {
	return c.name
}

// Symbol 返回货币符号
func (c Currency) Symbol() string {
	return c.symbol
}

// IsZero 检查是否为零值
func (c Currency) IsZero() bool {
	return c.code == ""
}

// Equals 比较两个货币是否相等
func (c Currency) Equals(other Currency) bool {
	return c.code == other.code
}

// String 实现 Stringer 接口
func (c Currency) String() string {
	if c.IsZero() {
		return "Unknown"
	}
	return c.code
}

// NewCurrency 从货币代码创建 Currency
func NewCurrency(code string) (Currency, error) {
	if code == "" {
		return Currency{}, errors.New("currency code cannot be empty")
	}
	if currency, ok := currencyMap[code]; ok {
		return currency, nil
	}
	return Currency{}, errors.New("unsupported currency: " + code)
}

// MustCurrency 从货币代码创建 Currency，如果无效则 panic
func MustCurrency(code string) Currency {
	c, err := NewCurrency(code)
	if err != nil {
		panic(err)
	}
	return c
}
