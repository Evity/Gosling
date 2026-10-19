package service

import (
	"GList/internal/application/assembler"
	"GList/internal/application/dto"
	"GList/internal/domain/platform"
	"context"
)

func (s *PlatformService) Checkout(ctx context.Context, id string) (dto.CheckoutDTO, error) {
	if s.payments == nil {
		return dto.CheckoutDTO{}, platform.ErrNotConfigured
	}
	o, e := s.store.GetOrder(ctx, id)
	if e != nil {
		return dto.CheckoutDTO{}, e
	}
	if o.Mode != platform.Live || !s.allowLive {
		return dto.CheckoutDTO{}, platform.ErrLiveDisabled
	}
	intent, e := s.store.ReserveCheckout(ctx, id)
	if e != nil {
		return dto.CheckoutDTO{}, e
	}
	session, e := s.payments.CreateCheckout(ctx, intent)
	if e != nil {
		return dto.CheckoutDTO{}, e
	}
	if e = s.store.AttachCheckout(ctx, id, session); e != nil {
		return dto.CheckoutDTO{}, e
	}
	updated, e := s.store.GetOrder(ctx, id)
	if e != nil {
		return dto.CheckoutDTO{}, e
	}
	return dto.CheckoutDTO{ID: session.ID, URL: session.URL, OrderID: id, CheckoutURL: session.URL, Status: updated.Status, Mode: string(updated.Mode), Environment: "test", SessionID: session.ID}, nil
}

func (s *PlatformService) DemoPay(ctx context.Context, id string) (dto.PlatformOrderDTO, error) {
	o, e := s.store.PayDemoOrder(ctx, id)
	if e != nil {
		return dto.PlatformOrderDTO{}, e
	}
	return assembler.PlatformOrder(o), nil
}

func (s *PlatformService) Webhook(ctx context.Context, body []byte, signature string) (bool, error) {
	if s.payments == nil {
		return false, platform.ErrNotConfigured
	}
	event, e := s.payments.VerifyWebhook(ctx, body, signature)
	if e != nil {
		return false, e
	}
	if event.Status == "ignored" || event.OrderID == "" {
		return false, nil
	}
	return s.store.ApplyPayment(ctx, event)
}

func (s *PlatformService) Webhooks(ctx context.Context) ([]dto.PlatformWebhookDTO, error) {
	v, e := s.store.Webhooks(ctx)
	if e != nil {
		return nil, e
	}
	out := make([]dto.PlatformWebhookDTO, len(v))
	for i, w := range v {
		out[i] = dto.PlatformWebhookDTO{ID: w.ID, Type: w.Type, OrderID: w.OrderID, Status: w.Status, ReceivedAt: w.ReceivedAt}
	}
	return out, nil
}
