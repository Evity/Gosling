package platform

import "testing"

func liveOrder(status string) Order {
	return Order{ID: "order-1", Lines: []OrderLine{{ProductID: "product-1", Quantity: 1, UnitAmountMinor: 1250}}, AmountMinor: 1250, Currency: "USD", Mode: Live, Status: status}
}

func paymentEvent(status string) PaymentEvent {
	return PaymentEvent{ID: "evt-1", Type: "checkout.session.completed", OrderID: "order-1", IntentID: "order-1.checkout", SessionID: "sess-1", AmountMinor: 1250, Currency: "USD", Status: status}
}

func TestOrderReserveCheckoutKeepsPendingStatus(t *testing.T) {
	reserved, intent, err := liveOrder(orderStatusPending).ReserveCheckout()
	if err != nil {
		t.Fatal(err)
	}
	if reserved.Status != orderStatusPending || reserved.IntentID != "order-1.checkout" || intent.ID != reserved.IntentID {
		t.Fatalf("reserved=%+v intent=%+v", reserved, intent)
	}
}

func TestOrderReserveCheckoutIsIdempotent(t *testing.T) {
	o := liveOrder(orderStatusPending)
	o.IntentID = "existing-intent"
	reserved, intent, err := o.ReserveCheckout()
	if err != nil || reserved.IntentID != "existing-intent" || intent.ID != "existing-intent" {
		t.Fatalf("reserved=%+v intent=%+v err=%v", reserved, intent, err)
	}
}

func TestOrderAttachCheckoutIsIdempotentAndRejectsDifferentSession(t *testing.T) {
	o := liveOrder(orderStatusPending)
	o.IntentID = "order-1.checkout"
	attached, err := o.AttachCheckout(CheckoutSession{ID: "sess-1", URL: "https://pay.test"})
	if err != nil || attached.SessionID != "sess-1" {
		t.Fatalf("attached=%+v err=%v", attached, err)
	}
	if _, err := attached.AttachCheckout(CheckoutSession{ID: "sess-1", URL: "https://pay.test"}); err != nil {
		t.Fatalf("repeat attach: %v", err)
	}
	if _, err := attached.AttachCheckout(CheckoutSession{ID: "sess-2"}); err != ErrConflict {
		t.Fatalf("different session err=%v", err)
	}
}

func TestOrderAttachCheckoutRejectsEmptySessionAndPaidBlankSession(t *testing.T) {
	o := liveOrder(orderStatusPending)
	o.IntentID = "order-1.checkout"
	if _, err := o.AttachCheckout(CheckoutSession{}); err != ErrInvalidInput {
		t.Fatalf("empty session err=%v", err)
	}
	paid := o
	paid.Status = orderStatusPaid
	if _, err := paid.AttachCheckout(CheckoutSession{ID: "sess-1"}); err != ErrConflict {
		t.Fatalf("paid blank session err=%v", err)
	}
}

func TestOrderPayDemoIsTerminalAndRejectsLive(t *testing.T) {
	o := Order{ID: "demo", Mode: Demo, Status: orderStatusPending}
	paid, err := o.PayDemo()
	if err != nil || paid.Status != orderStatusPaid {
		t.Fatalf("paid=%+v err=%v", paid, err)
	}
	repeated, err := paid.PayDemo()
	if err != nil || repeated.Status != orderStatusPaid {
		t.Fatalf("repeat=%+v err=%v", repeated, err)
	}
	if _, err := liveOrder(orderStatusPending).PayDemo(); err != ErrConflict {
		t.Fatalf("live pay err=%v", err)
	}
}

func TestOrderApplyPaymentMatchesAuthorityAndTransitions(t *testing.T) {
	o := liveOrder(orderStatusPending)
	o.IntentID = "order-1.checkout"
	paid, restore, err := o.ApplyPayment(paymentEvent(orderStatusPaid))
	if err != nil || restore || paid.Status != orderStatusPaid || paid.SessionID != "sess-1" {
		t.Fatalf("paid=%+v restore=%v err=%v", paid, restore, err)
	}
	if _, rejectedRestore, rejectedErr := paid.ApplyPayment(paymentEvent(orderStatusCanceled)); rejectedErr != ErrConflict || rejectedRestore {
		t.Fatalf("paid cancellation err=%v restore=%v", rejectedErr, rejectedRestore)
	}
	canceled, restore, err := o.ApplyPayment(paymentEvent(orderStatusCanceled))
	if err != nil || !restore || canceled.Status != orderStatusCanceled {
		t.Fatalf("canceled=%+v restore=%v err=%v", canceled, restore, err)
	}
	if _, _, err := o.ApplyPayment(PaymentEvent{ID: "evt-1", Type: "x", OrderID: "other", IntentID: o.IntentID, SessionID: "sess-1", AmountMinor: o.AmountMinor, Currency: o.Currency, Status: orderStatusPaid}); err != ErrConflict {
		t.Fatalf("mismatch err=%v", err)
	}
}

func TestOrderApplyPaymentRejectsMismatchedAuthorityFields(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*PaymentEvent)
		want   error
	}{
		{name: "mode", mutate: func(event *PaymentEvent) { event.LiveMode = true }, want: ErrInvalidInput},
		{name: "order id", mutate: func(event *PaymentEvent) { event.OrderID = "other" }, want: ErrConflict},
		{name: "intent id", mutate: func(event *PaymentEvent) { event.IntentID = "other" }, want: ErrConflict},
		{name: "amount", mutate: func(event *PaymentEvent) { event.AmountMinor++ }, want: ErrConflict},
		{name: "currency", mutate: func(event *PaymentEvent) { event.Currency = "EUR" }, want: ErrConflict},
		{name: "session", mutate: func(event *PaymentEvent) { event.SessionID = "other" }, want: ErrConflict},
		{name: "invalid id", mutate: func(event *PaymentEvent) { event.ID = "" }, want: ErrInvalidInput},
		{name: "invalid type", mutate: func(event *PaymentEvent) { event.Type = "" }, want: ErrInvalidInput},
		{name: "invalid status", mutate: func(event *PaymentEvent) { event.Status = "unknown" }, want: ErrInvalidInput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			event := paymentEvent(orderStatusPaid)
			tc.mutate(&event)
			o := liveOrder(orderStatusPending)
			o.IntentID = "order-1.checkout"
			o.SessionID = "sess-1"
			if _, _, err := o.ApplyPayment(event); err != tc.want {
				t.Fatalf("err=%v, want %v", err, tc.want)
			}
		})
	}
}

func TestOrderApplyPaymentAllowsZeroAmountWhenOrderMatches(t *testing.T) {
	o := Order{ID: "free", AmountMinor: 0, Currency: "USD", Mode: Live, Status: orderStatusPending, IntentID: "free.checkout"}
	event := PaymentEvent{ID: "evt-free", Type: "checkout.session.completed", OrderID: o.ID, IntentID: o.IntentID, SessionID: "sess-free", AmountMinor: 0, Currency: o.Currency, Status: orderStatusPaid}
	paid, restore, err := o.ApplyPayment(event)
	if err != nil || restore || paid.Status != orderStatusPaid {
		t.Fatalf("paid=%+v restore=%v err=%v", paid, restore, err)
	}
}

func TestOrderApplyPaymentPreservesTerminalStates(t *testing.T) {
	o := liveOrder(orderStatusPending)
	o.IntentID = "order-1.checkout"
	paid, _, err := o.ApplyPayment(paymentEvent(orderStatusPaid))
	if err != nil {
		t.Fatal(err)
	}
	if _, rejectedRestore, rejectedErr := paid.ApplyPayment(paymentEvent(orderStatusCanceled)); rejectedErr != ErrConflict || rejectedRestore {
		t.Fatalf("paid cancellation err=%v restore=%v", rejectedErr, rejectedRestore)
	}
	canceled, restore, err := o.ApplyPayment(paymentEvent(orderStatusCanceled))
	if err != nil || !restore {
		t.Fatalf("canceled=%+v restore=%v err=%v", canceled, restore, err)
	}
	if _, rejectedRestore, rejectedErr := canceled.ApplyPayment(paymentEvent(orderStatusPaid)); rejectedErr != ErrConflict || rejectedRestore {
		t.Fatalf("canceled payment err=%v restore=%v", rejectedErr, rejectedRestore)
	}
}

func TestOrderCancelRestoresOnlyActiveReservation(t *testing.T) {
	canceled, restore, err := liveOrder(orderStatusPending).Cancel()
	if err != nil || !restore || canceled.Status != orderStatusCanceled {
		t.Fatalf("canceled=%+v restore=%v err=%v", canceled, restore, err)
	}
	repeated, restore, err := canceled.Cancel()
	if err != nil || restore || repeated.Status != orderStatusCanceled {
		t.Fatalf("repeat=%+v restore=%v err=%v", repeated, restore, err)
	}
	if _, restore, err := liveOrder(orderStatusPaid).Cancel(); err != ErrConflict || restore {
		t.Fatalf("paid cancellation err=%v restore=%v", err, restore)
	}
}
