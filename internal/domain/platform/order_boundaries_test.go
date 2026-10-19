package platform

import (
	"errors"
	"testing"
)

func TestPaymentRejectsMismatchedAuthorityFields(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Order, *PaymentEvent)
		want   error
	}{
		{"event id", func(_ *Order, e *PaymentEvent) { e.ID = "" }, ErrInvalidInput},
		{"event type", func(_ *Order, e *PaymentEvent) { e.Type = "" }, ErrInvalidInput},
		{"live event", func(_ *Order, e *PaymentEvent) { e.LiveMode = true }, ErrInvalidInput},
		{"missing order", func(_ *Order, e *PaymentEvent) { e.OrderID = "" }, ErrInvalidInput},
		{"missing session", func(_ *Order, e *PaymentEvent) { e.SessionID = "" }, ErrInvalidInput},
		{"unknown status", func(_ *Order, e *PaymentEvent) { e.Status = "ignored" }, ErrInvalidInput},
		{"demo order", func(o *Order, _ *PaymentEvent) { o.Mode = Demo }, ErrConflict},
		{"order mismatch", func(_ *Order, e *PaymentEvent) { e.OrderID = "other" }, ErrConflict},
		{"intent mismatch", func(_ *Order, e *PaymentEvent) { e.IntentID = "other" }, ErrConflict},
		{"no reserved intent", func(o *Order, _ *PaymentEvent) { o.IntentID = "" }, ErrConflict},
		{"amount mismatch", func(_ *Order, e *PaymentEvent) { e.AmountMinor++ }, ErrConflict},
		{"currency mismatch", func(_ *Order, e *PaymentEvent) { e.Currency = "EUR" }, ErrConflict},
		{"session mismatch", func(o *Order, _ *PaymentEvent) { o.SessionID = "other" }, ErrConflict},
		{"paid after cancellation", func(o *Order, _ *PaymentEvent) { o.Status = orderStatusCanceled }, ErrConflict},
		{"cancel after payment", func(o *Order, e *PaymentEvent) { o.Status = orderStatusPaid; e.Status = orderStatusCanceled }, ErrConflict},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			order := liveOrder(orderStatusPending)
			order.IntentID = "order-1.checkout"
			event := paymentEvent(orderStatusPaid)
			test.change(&order, &event)

			_, restore, err := order.ApplyPayment(event)

			if !errors.Is(err, test.want) || restore {
				t.Fatalf("err=%v restore=%v, want %v without stock release", err, restore, test.want)
			}
		})
	}
}

func TestPaymentAcceptsMatchingZeroAmountWithoutRestoringStock(t *testing.T) {
	order := liveOrder(orderStatusPending)
	order.IntentID = "order-1.checkout"
	order.AmountMinor = 0
	event := paymentEvent(orderStatusPaid)
	event.AmountMinor = 0

	paid, restore, err := order.ApplyPayment(event)

	if err != nil || restore || paid.Status != orderStatusPaid || paid.SessionID != event.SessionID {
		t.Fatalf("paid=%+v restore=%v err=%v", paid, restore, err)
	}
	if order.Status != orderStatusPending || order.SessionID != "" {
		t.Fatal("payment mutated original order")
	}
}

func TestCheckoutIntentDoesNotAliasOriginalOrderLines(t *testing.T) {
	order := liveOrder(orderStatusPending)

	_, intent, err := order.ReserveCheckout()

	if err != nil {
		t.Fatal(err)
	}
	intent.Lines[0].Quantity = 99
	if order.Lines[0].Quantity != 1 {
		t.Fatal("checkout intent exposes original order lines")
	}
}
