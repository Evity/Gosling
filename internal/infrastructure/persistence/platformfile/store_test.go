package platformfile

import (
	"context"
	"testing"

	"GList/internal/domain/platform"
)

func TestStoreImportProductsRollsBackWhenLaterProductIsInvalid(t *testing.T) {
	s, err := New(t.TempDir() + "/state.json")
	if err != nil {
		t.Fatal(err)
	}
	before, err := s.Products(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	err = s.ImportProducts(context.Background(), []platform.Product{{ID: "new", Title: "New", Currency: "USD", Stock: 1}, {ID: "bad", AmountMinor: -1, Currency: "USD"}})
	if err == nil {
		t.Fatal("expected invalid product")
	}
	after, err := s.Products(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("products changed: before=%d after=%d", len(before), len(after))
	}
}

func TestStoreCreateOrderRollsBackWhenLaterLineCannotReserve(t *testing.T) {
	s, err := New(t.TempDir() + "/state.json")
	if err != nil {
		t.Fatal(err)
	}
	before, err := s.Products(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateOrder(context.Background(), platform.Order{ID: "order", Mode: platform.Demo, Lines: []platform.OrderLine{{ProductID: before[0].ID, Title: before[0].Title, Quantity: 1, UnitAmountMinor: before[0].AmountMinor}, {ProductID: "missing", Quantity: 1}}, AmountMinor: before[0].AmountMinor, Currency: before[0].Currency})
	if err == nil {
		t.Fatal("expected missing product")
	}
	after, err := s.Products(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if after[0].Stock != before[0].Stock {
		t.Fatalf("stock changed: before=%d after=%d", before[0].Stock, after[0].Stock)
	}
}

func TestStorePaymentTransitionsCheckoutOrderAndDeduplicatesEvents(t *testing.T) {
	ctx := context.Background()
	path := t.TempDir() + "/state.json"
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	product := platform.Product{ID: "live-product", Title: "Live", AmountMinor: 100, Currency: "USD", Stock: 2, Mode: platform.Live, Source: "local"}
	if saveErr := s.SaveProduct(ctx, product); saveErr != nil {
		t.Fatal(saveErr)
	}
	order, err := s.CreateOrder(ctx, platform.Order{ID: "live-order", Mode: platform.Live, AmountMinor: 100, Currency: "USD", Lines: []platform.OrderLine{{ProductID: product.ID, Title: product.Title, Quantity: 1, UnitAmountMinor: product.AmountMinor}}})
	if err != nil {
		t.Fatal(err)
	}
	intent, err := s.ReserveCheckout(ctx, order.ID)
	if err != nil || intent.ID == "" {
		t.Fatalf("intent=%+v err=%v", intent, err)
	}
	updated, err := s.GetOrder(ctx, order.ID)
	if err != nil || updated.Status != "pending" {
		t.Fatalf("reserved order=%+v err=%v", updated, err)
	}
	if attachErr := s.AttachCheckout(ctx, order.ID, platform.CheckoutSession{ID: "session-1", URL: "https://pay.test"}); attachErr != nil {
		t.Fatal(attachErr)
	}
	event := platform.PaymentEvent{ID: "event-expired", Type: "checkout.session.expired", OrderID: order.ID, IntentID: intent.ID, SessionID: "session-1", AmountMinor: 100, Currency: "USD", Status: "canceled"}
	accepted, err := s.ApplyPayment(ctx, event)
	if err != nil || !accepted {
		t.Fatalf("accepted=%v err=%v", accepted, err)
	}
	accepted, err = s.ApplyPayment(ctx, event)
	if err != nil || accepted {
		t.Fatalf("duplicate accepted=%v err=%v", accepted, err)
	}
	products, err := s.Products(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if products[len(products)-1].Stock != 2 {
		t.Fatalf("stock=%d, want 2", products[len(products)-1].Stock)
	}
	paid := event
	paid.ID = "event-paid"
	paid.Type = "checkout.session.completed"
	paid.Status = "paid"
	if _, applyErr := s.ApplyPayment(ctx, paid); applyErr != platform.ErrConflict {
		t.Fatalf("paid revival err=%v", applyErr)
	}
	reopened, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := reopened.GetOrder(ctx, order.ID)
	if err != nil || persisted.Status != "canceled" {
		t.Fatalf("persisted=%+v err=%v", persisted, err)
	}
}

func TestStorePaymentValidatesInvalidDuplicateBeforeDeduplication(t *testing.T) {
	ctx := context.Background()
	s, err := New(t.TempDir() + "/state.json")
	if err != nil {
		t.Fatal(err)
	}
	product := platform.Product{ID: "live-product", Title: "Live", AmountMinor: 100, Currency: "USD", Stock: 2, Mode: platform.Live, Source: "local"}
	if saveErr := s.SaveProduct(ctx, product); saveErr != nil {
		t.Fatal(saveErr)
	}
	order, err := s.CreateOrder(ctx, platform.Order{ID: "live-order", Mode: platform.Live, AmountMinor: 100, Currency: "USD", Lines: []platform.OrderLine{{ProductID: product.ID, Title: product.Title, Quantity: 1, UnitAmountMinor: product.AmountMinor}}})
	if err != nil {
		t.Fatal(err)
	}
	intent, err := s.ReserveCheckout(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	event := platform.PaymentEvent{ID: "event-paid", Type: "checkout.session.completed", OrderID: order.ID, IntentID: intent.ID, SessionID: "session-1", AmountMinor: 100, Currency: "USD", Status: "paid"}
	if applied, applyErr := s.ApplyPayment(ctx, event); applyErr != nil || !applied {
		t.Fatalf("accepted=%v err=%v", applied, applyErr)
	}
	event.Status = "invalid"
	if applied, applyErr := s.ApplyPayment(ctx, event); applyErr != platform.ErrInvalidInput || applied {
		t.Fatalf("invalid duplicate accepted=%v err=%v", applied, applyErr)
	}
}

func TestStoreApplyPaymentRollsBackWhenPersistenceFails(t *testing.T) {
	ctx := context.Background()
	s, err := New(t.TempDir() + "/state.json")
	if err != nil {
		t.Fatal(err)
	}
	product := platform.Product{ID: "live-product", Title: "Live", AmountMinor: 100, Currency: "USD", Stock: 2, Mode: platform.Live, Source: "local"}
	if saveErr := s.SaveProduct(ctx, product); saveErr != nil {
		t.Fatal(saveErr)
	}
	order, err := s.CreateOrder(ctx, platform.Order{ID: "live-order", Mode: platform.Live, AmountMinor: 100, Currency: "USD", Lines: []platform.OrderLine{{ProductID: product.ID, Title: product.Title, Quantity: 1, UnitAmountMinor: product.AmountMinor}}})
	if err != nil {
		t.Fatal(err)
	}
	intent, err := s.ReserveCheckout(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	session := platform.CheckoutSession{ID: "session-1"}
	if attachErr := s.AttachCheckout(ctx, order.ID, session); attachErr != nil {
		t.Fatal(attachErr)
	}
	before, err := s.Products(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s.path = t.TempDir()
	event := platform.PaymentEvent{ID: "event-expired", Type: "checkout.session.expired", OrderID: order.ID, IntentID: intent.ID, SessionID: session.ID, AmountMinor: 100, Currency: "USD", Status: "canceled"}
	if applied, applyErr := s.ApplyPayment(ctx, event); applyErr == nil || applied {
		t.Fatalf("accepted=%v err=%v", applied, applyErr)
	}
	after, err := s.Products(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if after[len(after)-1].Stock != before[len(before)-1].Stock {
		t.Fatalf("stock changed after rollback: before=%d after=%d", before[len(before)-1].Stock, after[len(after)-1].Stock)
	}
	current, err := s.GetOrder(ctx, order.ID)
	if err != nil || current.Status != "pending" {
		t.Fatalf("order after rollback=%+v err=%v", current, err)
	}
}
