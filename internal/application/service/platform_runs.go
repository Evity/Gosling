package service

import (
	"GList/internal/application/assembler"
	"GList/internal/application/dto"
	"GList/internal/domain/platform"
	"context"
	"time"
)

const shopifyProvider = "shopify"
const shopifyProductsAction = "products"

func (s *PlatformService) Providers(ctx context.Context) ([]dto.PlatformProviderDTO, error) {
	if s.connectors == nil {
		return []dto.PlatformProviderDTO{}, nil
	}
	return assembler.PlatformProviders(s.connectors.Catalog()), nil
}

func (s *PlatformService) Run(ctx context.Context, req dto.PlatformActionRequest) (dto.PlatformExecutionDTO, error) {
	mode, e := parseMode(req.Mode)
	if e != nil {
		return dto.PlatformExecutionDTO{}, e
	}
	if mode == platform.Live && !s.allowLive {
		return dto.PlatformExecutionDTO{}, platform.ErrLiveDisabled
	}
	if s.connectors == nil {
		return dto.PlatformExecutionDTO{}, platform.ErrNotConfigured
	}
	started := time.Now().UTC()
	result, runErr := s.connectors.Execute(ctx, platform.ActionRequest{Provider: req.Provider, Action: req.Action, Mode: mode, Input: req.Input, IdempotencyKey: req.IdempotencyKey})
	duration := time.Since(started).Milliseconds()
	id, idErr := randomID("run")
	if idErr != nil {
		return dto.PlatformExecutionDTO{}, idErr
	}
	ex := platform.Execution{ID: id, Provider: req.Provider, Action: req.Action, Mode: mode, StartedAt: started, DurationMS: duration, Items: result.Items, Summary: result.Summary, Text: result.Text, Status: "succeeded"}
	if runErr != nil {
		ex.Status = "failed"
		ex.Error = safeError(runErr)
		if saveErr := s.store.SaveExecution(ctx, ex); saveErr != nil {
			return dto.PlatformExecutionDTO{}, saveErr
		}
		return assembler.PlatformExecution(ex), runErr
	}
	if e = s.store.SaveExecution(ctx, ex); e != nil {
		return dto.PlatformExecutionDTO{}, e
	}
	return assembler.PlatformExecution(ex), nil
}

func (s *PlatformService) Executions(ctx context.Context) ([]dto.PlatformExecutionDTO, error) {
	v, e := s.store.Executions(ctx)
	if e != nil {
		return nil, e
	}
	return assembler.PlatformExecutions(v), nil
}

func (s *PlatformService) Overview(ctx context.Context) (dto.PlatformOverviewDTO, error) {
	products, e := s.store.Products(ctx)
	if e != nil {
		return dto.PlatformOverviewDTO{}, e
	}
	orders, e := s.store.Orders(ctx)
	if e != nil {
		return dto.PlatformOverviewDTO{}, e
	}
	runs, e := s.store.Executions(ctx)
	if e != nil {
		return dto.PlatformOverviewDTO{}, e
	}
	providers, e := s.Providers(ctx)
	if e != nil {
		return dto.PlatformOverviewDTO{}, e
	}
	rev := map[string]*dto.RevenueDTO{}
	for _, o := range orders {
		if o.Status != "paid" {
			continue
		}
		key := string(o.Mode) + ":" + o.Currency
		if rev[key] == nil {
			rev[key] = &dto.RevenueDTO{Currency: o.Currency, Mode: string(o.Mode)}
		}
		rev[key].AmountMinor += o.AmountMinor
	}
	out := dto.PlatformOverviewDTO{ProductCount: len(products), OrderCount: len(orders), RunCount: len(runs), ProviderCount: len(providers), Revenue: []dto.RevenueDTO{}, RecentRuns: assembler.PlatformExecutions(lastRuns(runs, 10))}
	for _, r := range rev {
		out.Revenue = append(out.Revenue, *r)
	}
	return out, nil
}

func (s *PlatformService) ImportShopify(ctx context.Context, modeText string) (dto.ImportProductsResponse, error) {
	mode, e := parseMode(modeText)
	if e != nil {
		return dto.ImportProductsResponse{}, e
	}
	if mode == platform.Live && !s.allowLive {
		return dto.ImportProductsResponse{}, platform.ErrLiveDisabled
	}
	if s.connectors == nil {
		return dto.ImportProductsResponse{}, platform.ErrNotConfigured
	}
	started := time.Now().UTC()
	result, e := s.connectors.Execute(ctx, platform.ActionRequest{Provider: shopifyProvider, Action: shopifyProductsAction, Mode: mode})
	if e != nil {
		return dto.ImportProductsResponse{}, e
	}
	products := result.Products
	if len(products) > 0 {
		if e = s.store.ImportProducts(ctx, products); e != nil {
			runID, idErr := randomID("run")
			if idErr == nil {
				if saveErr := s.store.SaveExecution(ctx, platform.Execution{ID: runID, Provider: shopifyProvider, Action: shopifyProductsAction, Mode: mode, Status: "failed", StartedAt: started, DurationMS: time.Since(started).Milliseconds(), Summary: "shopify import failed", Error: safeError(e)}); saveErr != nil {
					return dto.ImportProductsResponse{}, saveErr
				}
			}
			return dto.ImportProductsResponse{}, e
		}
	}
	runID, idErr := randomID("run")
	if idErr != nil {
		return dto.ImportProductsResponse{}, idErr
	}
	if saveErr := s.store.SaveExecution(ctx, platform.Execution{ID: runID, Provider: shopifyProvider, Action: shopifyProductsAction, Mode: mode, Status: "succeeded", StartedAt: started, DurationMS: time.Since(started).Milliseconds(), Summary: result.Summary, Items: result.Items, Text: result.Text}); saveErr != nil {
		return dto.ImportProductsResponse{}, saveErr
	}
	return dto.ImportProductsResponse{Imported: len(products), Mode: string(mode)}, nil
}

func (s *PlatformService) Notify(ctx context.Context, req dto.NotificationRequest) (dto.PlatformExecutionDTO, error) {
	action := "notify"
	input := map[string]string{"message": req.Message}
	if input["message"] == "" {
		input["message"] = req.Body
	}
	if req.Provider == "resend" {
		action = "email"
		input = map[string]string{"to": req.To, "subject": req.Subject, "body": req.Body}
	} else if req.Provider != "slack" && req.Provider != "discord" {
		return dto.PlatformExecutionDTO{}, platform.ErrNotFound
	}
	return s.Run(ctx, dto.PlatformActionRequest{Provider: req.Provider, Action: action, Mode: req.Mode, Input: input})
}

func (s *PlatformService) Summarize(ctx context.Context, req dto.SummarizeRequest) (dto.PlatformExecutionDTO, error) {
	return s.Run(ctx, dto.PlatformActionRequest{Provider: req.Provider, Action: "summarize", Mode: req.Mode, Input: map[string]string{"text": req.Text}})
}
