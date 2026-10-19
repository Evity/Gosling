package platformfile

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"GList/internal/domain/platform"
)

func TestStoreReserveCheckoutNoOpRetrySkipsPersistence(t *testing.T) {
	ctx := context.Background()
	s, order := newPaymentTestStore(t, platform.Live)
	first, err := s.ReserveCheckout(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	makeStorePathInvalid(t, s)

	retried, err := s.ReserveCheckout(ctx, order.ID)
	if err != nil {
		t.Fatalf("idempotent retry failed: %v", err)
	}
	if retried.ID != first.ID || retried.OrderID != first.OrderID {
		t.Fatalf("retry intent=%+v, first=%+v", retried, first)
	}
}

func TestStorePayDemoNoOpRetrySkipsPersistence(t *testing.T) {
	ctx := context.Background()
	s, order := newPaymentTestStore(t, platform.Demo)
	first, err := s.PayDemoOrder(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	makeStorePathInvalid(t, s)

	retried, err := s.PayDemoOrder(ctx, order.ID)
	if err != nil {
		t.Fatalf("idempotent retry failed: %v", err)
	}
	if retried.Status != first.Status || retried.Status != statusPaid {
		t.Fatalf("retry order=%+v, first=%+v", retried, first)
	}
}

func TestStoreExpireNoOpRetrySkipsPersistence(t *testing.T) {
	ctx := context.Background()
	s, order := newPaymentTestStore(t, platform.Live)
	first, err := s.ExpireOrder(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	makeStorePathInvalid(t, s)

	retried, err := s.ExpireOrder(ctx, order.ID)
	if err != nil {
		t.Fatalf("idempotent retry failed: %v", err)
	}
	if retried.Status != first.Status || retried.Status != statusCanceled {
		t.Fatalf("retry order=%+v, first=%+v", retried, first)
	}
}

func newPaymentTestStore(t *testing.T, mode platform.Mode) (*Store, platform.Order) {
	t.Helper()
	s, err := New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	product := platform.Product{ID: "payment-product", Title: "Payment", AmountMinor: 100, Currency: "USD", Stock: 2, Mode: mode, Source: "test"}
	if saveErr := s.SaveProduct(context.Background(), product); saveErr != nil {
		t.Fatal(saveErr)
	}
	order, err := s.CreateOrder(context.Background(), platform.Order{ID: "payment-order", Mode: mode, AmountMinor: 100, Currency: "USD", Lines: []platform.OrderLine{{ProductID: product.ID, Title: product.Title, Quantity: 1, UnitAmountMinor: product.AmountMinor}}})
	if err != nil {
		t.Fatal(err)
	}
	return s, order
}

func makeStorePathInvalid(t *testing.T, s *Store) {
	t.Helper()
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("blocker"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.path = filepath.Join(blocker, "state.json")
}
