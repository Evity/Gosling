package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"GList/internal/application/dto"
	"GList/internal/application/service"
	"GList/internal/domain/platform"
	"GList/internal/infrastructure/persistence/platformfile"
)

func TestExistingLiveProductCannotOrderWhenLiveDisabled(t *testing.T) {
	ctx := context.Background()
	store, err := platformfile.New(filepath.Join(t.TempDir(), "platform.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = store.SaveProduct(ctx, platform.Product{ID: "live-test-product", Title: "Learning", Mode: platform.Live, Currency: "USD", AmountMinor: 100, Stock: 2}); err != nil {
		t.Fatal(err)
	}
	app := service.NewPlatformService(store, nil, nil, false)
	_, err = app.CreateOrder(ctx, dto.PlatformOrderRequest{Mode: "live", Items: []dto.PlatformOrderItemRequest{{ProductID: "live-test-product", Quantity: 1}}})
	if !errors.Is(err, platform.ErrLiveDisabled) {
		t.Fatalf("error=%v, want live disabled", err)
	}
	products, err := store.Products(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, product := range products {
		if product.ID == "live-test-product" && product.Stock != 2 {
			t.Fatalf("disabled order changed stock: %d", product.Stock)
		}
	}
}
