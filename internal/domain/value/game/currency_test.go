package game

import "testing"

func TestCurrency_Code(t *testing.T) {
	tests := []struct {
		name     string
		currency Currency
		want     string
	}{
		{"USD", USD, "USD"},
		{"CNY", CNY, "CNY"},
		{"EUR", EUR, "EUR"},
		{"GBP", GBP, "GBP"},
		{"JPY", JPY, "JPY"},
		{"Zero value", Currency{}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.currency.Code(); got != tt.want {
				t.Errorf("Currency.Code() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCurrency_Symbol(t *testing.T) {
	tests := []struct {
		name     string
		currency Currency
		want     string
	}{
		{"USD", USD, "$"},
		{"CNY", CNY, "¥"},
		{"EUR", EUR, "€"},
		{"GBP", GBP, "£"},
		{"JPY", JPY, "¥"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.currency.Symbol(); got != tt.want {
				t.Errorf("Currency.Symbol() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCurrency_IsZero(t *testing.T) {
	tests := []struct {
		name     string
		currency Currency
		want     bool
	}{
		{"Non-zero USD", USD, false},
		{"Non-zero CNY", CNY, false},
		{"Zero value", Currency{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.currency.IsZero(); got != tt.want {
				t.Errorf("Currency.IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCurrency_Equals(t *testing.T) {
	tests := []struct {
		name  string
		c1    Currency
		c2    Currency
		want  bool
	}{
		{"Same currency", USD, USD, true},
		{"Different currency", USD, CNY, false},
		{"Zero values", Currency{}, Currency{}, true},
		{"Zero and non-zero", Currency{}, USD, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.c1.Equals(tt.c2); got != tt.want {
				t.Errorf("Currency.Equals() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCurrency_String(t *testing.T) {
	tests := []struct {
		name     string
		currency Currency
		want     string
	}{
		{"USD", USD, "USD"},
		{"CNY", CNY, "CNY"},
		{"Zero value", Currency{}, "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.currency.String(); got != tt.want {
				t.Errorf("Currency.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewCurrency(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		want    Currency
		wantErr bool
	}{
		{"Valid USD", "USD", USD, false},
		{"Valid CNY", "CNY", CNY, false},
		{"Valid EUR", "EUR", EUR, false},
		{"Valid GBP", "GBP", GBP, false},
		{"Valid JPY", "JPY", JPY, false},
		{"Empty code", "", Currency{}, true},
		{"Invalid code", "XXX", Currency{}, true},
		{"Lowercase (invalid)", "usd", Currency{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewCurrency(tt.code)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewCurrency() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !got.Equals(tt.want) {
				t.Errorf("NewCurrency() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMustCurrency(t *testing.T) {
	// 测试有效货币
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("MustCurrency panicked for valid currency: %v", r)
		}
	}()
	
	c := MustCurrency("USD")
	if !c.Equals(USD) {
		t.Errorf("MustCurrency() = %v, want %v", c, USD)
	}
}

func TestMustCurrency_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("MustCurrency should panic for invalid currency")
		}
	}()
	
	MustCurrency("INVALID")
}

func TestMustCurrency_PanicEmpty(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("MustCurrency should panic for empty currency")
		}
	}()
	
	MustCurrency("")
}
