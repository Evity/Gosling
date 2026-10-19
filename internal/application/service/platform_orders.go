package service

import (
	"GList/internal/application/assembler"
	"GList/internal/application/dto"
	"GList/internal/domain/platform"
	"context"
	"math"
	"strings"
)

func (s *PlatformService) Products(ctx context.Context) ([]dto.PlatformProductDTO, error) {
	v, e := s.store.Products(ctx)
	if e != nil {
		return nil, e
	}
	return assembler.PlatformProducts(v), nil
}

func (s *PlatformService) SaveProduct(ctx context.Context, req dto.CreatePlatformProductRequest) (dto.PlatformProductDTO, error) {
	if req.Mode == "" {
		req.Mode = "demo"
	}
	mode, e := parseMode(req.Mode)
	if e != nil {
		return dto.PlatformProductDTO{}, e
	}
	if req.Currency != "USD" && req.Currency != "EUR" && req.Currency != "GBP" {
		return dto.PlatformProductDTO{}, platform.ErrInvalidInput
	}
	if len([]rune(strings.TrimSpace(req.Title))) == 0 || len([]rune(req.Title)) > 200 || len([]rune(req.Description)) > 4096 || req.AmountMinor < 0 || req.AmountMinor > 1_000_000_000_000 || req.Stock < 0 || req.Stock > 1_000_000_000 {
		return dto.PlatformProductDTO{}, platform.ErrInvalidInput
	}
	if mode == platform.Live && !s.allowLive {
		return dto.PlatformProductDTO{}, platform.ErrLiveDisabled
	}
	id, e := randomID("product")
	if e != nil {
		return dto.PlatformProductDTO{}, e
	}
	p := platform.Product{ID: id, Title: strings.TrimSpace(req.Title), Description: req.Description, AmountMinor: req.AmountMinor, Currency: req.Currency, Stock: req.Stock, Source: "local", ExternalID: req.ExternalID, Mode: mode}
	if e := s.store.SaveProduct(ctx, p); e != nil {
		return dto.PlatformProductDTO{}, e
	}
	return assembler.PlatformProduct(p), nil
}

func (s *PlatformService) Orders(ctx context.Context) ([]dto.PlatformOrderDTO, error) {
	v, e := s.store.Orders(ctx)
	if e != nil {
		return nil, e
	}
	return assembler.PlatformOrders(v), nil
}

func (s *PlatformService) CreateOrder(ctx context.Context, req dto.PlatformOrderRequest) (dto.PlatformOrderDTO, error) {
	mode, e := parseMode(req.Mode)
	if e != nil {
		return dto.PlatformOrderDTO{}, e
	}
	if mode == platform.Live && !s.allowLive {
		return dto.PlatformOrderDTO{}, platform.ErrLiveDisabled
	}
	if len(req.Items) == 0 {
		return dto.PlatformOrderDTO{}, platform.ErrInvalidInput
	}
	products, e := s.store.Products(ctx)
	if e != nil {
		return dto.PlatformOrderDTO{}, e
	}
	lines := make([]platform.OrderLine, 0, len(req.Items))
	var total int64
	currency := ""
	for _, item := range req.Items {
		if item.Quantity < 1 || item.Quantity > 100 {
			return dto.PlatformOrderDTO{}, platform.ErrInvalidInput
		}
		var p *platform.Product
		for i := range products {
			if products[i].ID == item.ProductID {
				p = &products[i]
				break
			}
		}
		if p == nil {
			return dto.PlatformOrderDTO{}, platform.ErrNotFound
		}
		if p.Mode != mode {
			return dto.PlatformOrderDTO{}, platform.ErrConflict
		}
		if currency != "" && currency != p.Currency {
			return dto.PlatformOrderDTO{}, platform.ErrConflict
		}
		currency = p.Currency
		if p.AmountMinor > math.MaxInt64/int64(item.Quantity) {
			return dto.PlatformOrderDTO{}, platform.ErrInvalidInput
		}
		part := p.AmountMinor * int64(item.Quantity)
		if total > math.MaxInt64-part {
			return dto.PlatformOrderDTO{}, platform.ErrInvalidInput
		}
		total += part
		lines = append(lines, platform.OrderLine{ProductID: p.ID, Title: p.Title, Quantity: item.Quantity, UnitAmountMinor: p.AmountMinor})
	}
	id, e := randomID("order")
	if e != nil {
		return dto.PlatformOrderDTO{}, e
	}
	o := platform.Order{ID: id, Lines: lines, AmountMinor: total, Currency: currency, Mode: mode, Status: "pending"}
	got, e := s.store.CreateOrder(ctx, o)
	if e != nil {
		return dto.PlatformOrderDTO{}, e
	}
	return assembler.PlatformOrder(got), nil
}
