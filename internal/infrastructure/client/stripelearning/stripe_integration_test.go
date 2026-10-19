package stripelearning_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"time"

	"GList/internal/application/dto"
	"GList/internal/application/service"
	"GList/internal/infrastructure/client/stripelearning"
	"GList/internal/infrastructure/persistence/platformfile"
)

func TestExpiredWebhookFlowsThroughServiceAndStore(t *testing.T) {
	ctx := context.Background()
	store, err := platformfile.New(t.TempDir() + "/state.json")
	if err != nil {
		t.Fatal(err)
	}
	creator := service.NewPlatformService(store, nil, nil, true)
	product, err := creator.SaveProduct(ctx, dto.CreatePlatformProductRequest{Title: "Game", AmountMinor: 100, Currency: "USD", Stock: 1, Mode: "live"})
	if err != nil {
		t.Fatal(err)
	}
	order, err := creator.CreateOrder(ctx, dto.PlatformOrderRequest{Mode: "live", Items: []dto.PlatformOrderItemRequest{{ProductID: product.ID, Quantity: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	intent, err := store.ReserveCheckout(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0)
	payload, err := json.Marshal(map[string]any{
		"id": "evt_expired", "type": "checkout.session.expired", "livemode": false,
		"data": map[string]any{"object": map[string]any{
			"id": "cs_expired", "amount_total": 100, "currency": "usd",
			"metadata": map[string]string{"order_id": order.ID, "intent_id": intent.ID},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	gateway, err := stripelearning.New(stripelearning.Options{WebhookSecret: "whsec_test", Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewPlatformService(store, nil, gateway, true)
	accepted, err := svc.Webhook(ctx, payload, fmt.Sprintf("t=%d,v1=%s", now.Unix(), sign("whsec_test", now, payload)))
	if err != nil || !accepted {
		t.Fatalf("webhook accepted=%v err=%v", accepted, err)
	}
	updated, err := store.GetOrder(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "canceled" || updated.SessionID != "cs_expired" {
		t.Fatalf("unexpected order after expiry: %+v", updated)
	}
	products, err := store.Products(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, product := range products {
		if product.ID == order.Lines[0].ProductID && product.Stock != 1 {
			t.Fatalf("reserved stock was not restored: %d", product.Stock)
		}
		if product.ID == order.Lines[0].ProductID {
			found = true
		}
	}
	if !found {
		t.Fatal("test product missing")
	}
}

func TestAsyncFailureCancelsAndZeroNoPaymentRequiredPays(t *testing.T) {
	for _, test := range []struct {
		name, eventType, paymentStatus, want string
		amount                               int64
	}{
		{name: "async failure", eventType: "checkout.session.async_payment_failed", want: "canceled", amount: 100},
		{name: "zero no payment required", eventType: "checkout.session.completed", paymentStatus: "no_payment_required", want: "paid", amount: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			store, err := platformfile.New(t.TempDir() + "/state.json")
			if err != nil {
				t.Fatal(err)
			}
			creator := service.NewPlatformService(store, nil, nil, true)
			product, err := creator.SaveProduct(ctx, dto.CreatePlatformProductRequest{Title: "Game", AmountMinor: test.amount, Currency: "USD", Stock: 1, Mode: "live"})
			if err != nil {
				t.Fatal(err)
			}
			order, err := creator.CreateOrder(ctx, dto.PlatformOrderRequest{Mode: "live", Items: []dto.PlatformOrderItemRequest{{ProductID: product.ID, Quantity: 1}}})
			if err != nil {
				t.Fatal(err)
			}
			intent, err := store.ReserveCheckout(ctx, order.ID)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Unix(1_700_000_000, 0)
			payload, err := json.Marshal(map[string]any{
				"id": "evt_" + test.name, "type": test.eventType, "livemode": false,
				"data": map[string]any{"object": map[string]any{"id": "cs_" + test.name, "payment_status": test.paymentStatus, "amount_total": test.amount, "currency": "usd", "metadata": map[string]string{"order_id": order.ID, "intent_id": intent.ID}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			gateway, err := stripelearning.New(stripelearning.Options{WebhookSecret: "whsec_test", Now: func() time.Time { return now }})
			if err != nil {
				t.Fatal(err)
			}
			accepted, err := service.NewPlatformService(store, nil, gateway, true).Webhook(ctx, payload, fmt.Sprintf("t=%d,v1=%s", now.Unix(), sign("whsec_test", now, payload)))
			if err != nil || !accepted {
				t.Fatalf("webhook accepted=%v err=%v", accepted, err)
			}
			updated, err := store.GetOrder(ctx, order.ID)
			if err != nil {
				t.Fatal(err)
			}
			if updated.Status != test.want {
				t.Fatalf("status=%q, want %q", updated.Status, test.want)
			}
		})
	}
}

func sign(secret string, at time.Time, payload []byte) string {
	h := hmac.New(sha256.New, []byte(secret))
	_, _ = h.Write([]byte(strconv.FormatInt(at.Unix(), 10) + "."))
	_, _ = h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}
