package platformfile

import (
	"GList/internal/domain/platform"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	statusPending  = "pending"
	statusPaid     = "paid"
	currencyUSD    = "USD"
	sourceDemo     = "demo"
	statusCanceled = "canceled"
)

func (s *Store) persistLocked() (err error) {
	if mkdirErr := os.MkdirAll(filepath.Dir(s.path), 0o700); mkdirErr != nil {
		return mkdirErr
	}
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".platform-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if removeErr := os.Remove(tmpName); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		return errors.Join(err, tmp.Close())
	}
	if _, err := tmp.Write(b); err != nil {
		return errors.Join(err, tmp.Close())
	}
	if err := tmp.Sync(); err != nil {
		return errors.Join(err, tmp.Close())
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return err
	}
	return nil
}

func contextErr(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
func cloneProducts(in []platform.Product) []platform.Product {
	return append([]platform.Product{}, in...)
}
func cloneOrder(o platform.Order) platform.Order {
	o.Lines = append([]platform.OrderLine(nil), o.Lines...)
	return o
}
func cloneOrders(in []platform.Order) []platform.Order {
	out := make([]platform.Order, len(in))
	for i, o := range in {
		out[i] = cloneOrder(o)
	}
	return out
}
func cloneExecution(e platform.Execution) platform.Execution {
	e.Items = append([]platform.Item(nil), e.Items...)
	return e
}
func cloneExecutions(in []platform.Execution) []platform.Execution {
	out := make([]platform.Execution, len(in))
	for i, e := range in {
		out[i] = cloneExecution(e)
	}
	return out
}
func cloneState(in fileState) fileState {
	out := fileState{SchemaVersion: in.SchemaVersion, Products: cloneProducts(in.Products), Orders: cloneOrders(in.Orders), Executions: cloneExecutions(in.Executions), Webhooks: append([]platform.WebhookReceipt(nil), in.Webhooks...), PaymentEvents: make(map[string]platform.PaymentEvent, len(in.PaymentEvents))}
	for k, v := range in.PaymentEvents {
		out.PaymentEvents[k] = v
	}
	return out
}
func demoProducts() []platform.Product {
	return []platform.Product{{ID: "demo-stardew", Title: "Stardew Valley", Description: "A relaxing farming adventure", AmountMinor: 1499, Currency: currencyUSD, Stock: 25, Source: sourceDemo, Mode: platform.Demo}, {ID: "demo-hades", Title: "Hades", Description: "A rogue-like dungeon crawler", AmountMinor: 2499, Currency: currencyUSD, Stock: 20, Source: sourceDemo, Mode: platform.Demo}, {ID: "demo-celeste", Title: "Celeste", Description: "A precision platformer", AmountMinor: 1999, Currency: "EUR", Stock: 15, Source: sourceDemo, Mode: platform.Demo}}
}
