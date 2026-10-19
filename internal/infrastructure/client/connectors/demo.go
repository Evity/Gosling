package connectors

import (
	"fmt"
	"unicode/utf8"

	"GList/internal/domain/platform"
)

func demoResult(request platform.ActionRequest) platform.ActionResult {
	name := request.Provider + "/" + request.Action
	result := platform.ActionResult{Summary: "demo: " + name}
	switch name {
	case "shopify/products":
		result.Products = []platform.Product{{ID: "demo-shopify-product", Title: "Demo product", Description: "Demo Shopify product", AmountMinor: 1999, Currency: "USD", Stock: 10, Source: "demo", ExternalID: "demo-shopify-1", Mode: platform.Demo}}
	case "openai/summarize":
		result.Text = "demo summary: " + trim(request.Input["text"], 160)
	case "resend/email":
		result.Text = "demo email accepted; no message was sent"
	case "slack/notify", "discord/notify":
		result.Text = "demo notification accepted; no message was sent"
	default:
		result.Items = []platform.Item{{ID: "demo-" + request.Action, Title: fmt.Sprintf("%s demo result", request.Provider), Subtitle: "sample data", URL: ""}}
	}
	return result
}

func trim(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	runes := []rune(value)
	return string(runes[:limit])
}
