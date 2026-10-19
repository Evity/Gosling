package assembler

import (
	"GList/internal/application/dto"
	"GList/internal/domain/platform"
)

func PlatformExecution(e platform.Execution) dto.PlatformExecutionDTO {
	out := dto.PlatformExecutionDTO{ID: e.ID, Provider: e.Provider, Action: e.Action, Mode: string(e.Mode), Status: e.Status, StartedAt: e.StartedAt, DurationMS: e.DurationMS, Summary: e.Summary, Text: e.Text, Error: e.Error}
	out.Items = make([]dto.PlatformItemDTO, len(e.Items))
	for i, item := range e.Items {
		out.Items[i] = dto.PlatformItemDTO{ID: item.ID, Title: item.Title, Subtitle: item.Subtitle, URL: item.URL}
	}
	return out
}
func PlatformExecutions(in []platform.Execution) []dto.PlatformExecutionDTO {
	out := make([]dto.PlatformExecutionDTO, len(in))
	for i, e := range in {
		out[i] = PlatformExecution(e)
	}
	return out
}
func PlatformProduct(p platform.Product) dto.PlatformProductDTO {
	return dto.PlatformProductDTO{ID: p.ID, Title: p.Title, Description: p.Description, AmountMinor: p.AmountMinor, Currency: p.Currency, Stock: p.Stock, Source: p.Source, ExternalID: p.ExternalID, Mode: string(p.Mode)}
}
func PlatformProducts(in []platform.Product) []dto.PlatformProductDTO {
	out := make([]dto.PlatformProductDTO, len(in))
	for i, p := range in {
		out[i] = PlatformProduct(p)
	}
	return out
}
func PlatformOrder(o platform.Order) dto.PlatformOrderDTO {
	out := dto.PlatformOrderDTO{ID: o.ID, AmountMinor: o.AmountMinor, Currency: o.Currency, Mode: string(o.Mode), Status: o.Status, CreatedAt: o.CreatedAt, IntentID: o.IntentID, SessionID: o.SessionID, CheckoutURL: o.CheckoutURL}
	out.Lines = make([]dto.PlatformOrderLineDTO, len(o.Lines))
	for i, l := range o.Lines {
		out.Lines[i] = dto.PlatformOrderLineDTO{ProductID: l.ProductID, Title: l.Title, Quantity: l.Quantity, UnitAmountMinor: l.UnitAmountMinor}
	}
	return out
}
func PlatformOrders(in []platform.Order) []dto.PlatformOrderDTO {
	out := make([]dto.PlatformOrderDTO, len(in))
	for i, o := range in {
		out[i] = PlatformOrder(o)
	}
	return out
}
func PlatformProviders(in []platform.Provider) []dto.PlatformProviderDTO {
	out := make([]dto.PlatformProviderDTO, len(in))
	for i, p := range in {
		out[i] = dto.PlatformProviderDTO{ID: p.ID, Name: p.Name, Category: p.Category, Description: p.Description, DocumentationURL: p.DocumentationURL, RequiredEnv: append([]string{}, p.RequiredEnv...), MissingEnv: append([]string{}, p.MissingEnv...), Configuration: p.Configuration}
		out[i].Actions = make([]dto.PlatformActionDTO, len(p.Actions))
		for j, a := range p.Actions {
			out[i].Actions[j] = dto.PlatformActionDTO{ID: a.ID, Label: a.Label, Description: a.Description, Mutating: a.Mutating, RequiredEnv: append([]string{}, a.RequiredEnv...)}
			out[i].Actions[j].Fields = make([]dto.PlatformInputFieldDTO, len(a.Fields))
			for k, f := range a.Fields {
				out[i].Actions[j].Fields[k] = dto.PlatformInputFieldDTO{Key: f.Key, Label: f.Label, Placeholder: f.Placeholder, Required: f.Required, Default: f.Default, Secret: f.Secret}
			}
		}
	}
	return out
}
