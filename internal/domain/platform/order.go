package platform

const (
	orderStatusPending  = "pending"
	orderStatusPaid     = "paid"
	orderStatusCanceled = "canceled"
)

func (o Order) ReserveCheckout() (Order, CheckoutIntent, error) {
	if o.Mode != Live || o.Status != orderStatusPending {
		return Order{}, CheckoutIntent{}, ErrConflict
	}
	if o.IntentID == "" {
		o.IntentID = o.ID + ".checkout"
	}
	return o, CheckoutIntent{ID: o.IntentID, OrderID: o.ID, AmountMinor: o.AmountMinor, Currency: o.Currency, Lines: append([]OrderLine(nil), o.Lines...)}, nil
}

func (o Order) AttachCheckout(session CheckoutSession) (Order, error) {
	if session.ID == "" {
		return Order{}, ErrInvalidInput
	}
	if o.Status == orderStatusCanceled || o.IntentID == "" {
		return Order{}, ErrConflict
	}
	if o.SessionID != "" && o.SessionID != session.ID {
		return Order{}, ErrConflict
	}
	if o.Status == orderStatusPaid && o.SessionID != session.ID {
		return Order{}, ErrConflict
	}
	o.SessionID = session.ID
	o.CheckoutURL = session.URL
	return o, nil
}

func (o Order) PayDemo() (Order, error) {
	if o.Mode != Demo || (o.Status != orderStatusPending && o.Status != orderStatusPaid) {
		return Order{}, ErrConflict
	}
	if o.Status == orderStatusPaid {
		return o, nil
	}
	o.Status = orderStatusPaid
	return o, nil
}

func (o Order) Cancel() (Order, bool, error) {
	if o.Status == orderStatusCanceled {
		return o, false, nil
	}
	if o.Status != orderStatusPending {
		return Order{}, false, ErrConflict
	}
	o.Status = orderStatusCanceled
	return o, true, nil
}

func (o Order) ApplyPayment(event PaymentEvent) (Order, bool, error) {
	if err := event.Validate(); err != nil {
		return Order{}, false, err
	}
	if o.Mode != Live || o.ID != event.OrderID || o.IntentID == "" || o.IntentID != event.IntentID || o.AmountMinor != event.AmountMinor || o.Currency != event.Currency || (o.SessionID != "" && o.SessionID != event.SessionID) {
		return Order{}, false, ErrConflict
	}
	if event.Status == orderStatusPaid {
		if o.Status == orderStatusCanceled {
			return Order{}, false, ErrConflict
		}
		o.SessionID = event.SessionID
		o.Status = orderStatusPaid
		return o, false, nil
	}
	if o.Status != orderStatusPending {
		return Order{}, false, ErrConflict
	}
	o.SessionID = event.SessionID
	o.Status = orderStatusCanceled
	return o, true, nil
}

func (event PaymentEvent) Validate() error {
	if event.ID == "" || event.OrderID == "" || event.Type == "" || event.LiveMode || event.SessionID == "" || (event.Status != orderStatusPaid && event.Status != orderStatusCanceled) {
		return ErrInvalidInput
	}
	return nil
}
