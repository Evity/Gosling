package service_test

import (
	"context"
	"testing"

	"GList/internal/application/dto"
	"GList/internal/application/service"
	"GList/internal/domain/platform"
	"GList/internal/infrastructure/persistence/platformfile"
)

type paymentFixture struct{ event platform.PaymentEvent }

func (p paymentFixture) CreateCheckout(context.Context, platform.CheckoutIntent) (platform.CheckoutSession, error) {
	return platform.CheckoutSession{ID: p.event.SessionID, URL: "https://pay.test"}, nil
}
func (p paymentFixture) VerifyWebhook(context.Context, []byte, string) (platform.PaymentEvent, error) {
	return p.event, nil
}

func TestPlatformServiceWebhookCanceledRestoresReservedStockAndBlocksPaidRevival(t *testing.T) {
	ctx := context.Background()
	store, err := platformfile.New(t.TempDir() + "/state.json")
	if err != nil {
		t.Fatal(err)
	}
	if saveErr := store.SaveProduct(ctx, platform.Product{ID: "live-product", Title: "Live", AmountMinor: 100, Currency: "USD", Stock: 2, Mode: platform.Live, Source: "local"}); saveErr != nil {
		t.Fatal(saveErr)
	}
	svc := service.NewPlatformService(store, nil, nil, true)
	order, err := svc.CreateOrder(ctx, dto.PlatformOrderRequest{Mode: "live", Items: []dto.PlatformOrderItemRequest{{ProductID: "live-product", Quantity: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	intent, err := store.ReserveCheckout(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	base := platform.PaymentEvent{ID: "evt-expired", Type: "checkout.session.expired", OrderID: order.ID, IntentID: intent.ID, SessionID: "sess-1", AmountMinor: 100, Currency: "USD", Status: "canceled"}
	svc = service.NewPlatformService(store, nil, paymentFixture{event: base}, true)
	accepted, err := svc.Webhook(ctx, nil, "sig")
	if err != nil || !accepted {
		t.Fatalf("expired webhook: accepted=%v err=%v", accepted, err)
	}
	products, err := store.Products(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if products[len(products)-1].Stock != 2 {
		t.Fatalf("stock not restored: %d", products[len(products)-1].Stock)
	}
	paid := base
	paid.ID = "evt-paid"
	paid.Type = "checkout.session.completed"
	paid.Status = "paid"
	_, err = service.NewPlatformService(store, nil, paymentFixture{event: paid}, true).Webhook(ctx, nil, "sig")
	if err == nil {
		t.Fatal("paid event revived canceled order")
	}
}
