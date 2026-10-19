package connectors

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"GList/internal/domain/platform"
)

func (r *Registry) executeLive(ctx context.Context, request platform.ActionRequest) (platform.ActionResult, error) {
	switch request.Provider {
	case providerGitHub:
		return r.github(ctx, request)
	case providerShopify:
		return r.shopify(ctx, request)
	case "stripe":
		return r.stripe(ctx, request)
	case providerIGDB:
		return r.igdb(ctx, request)
	case providerTMDB:
		return r.tmdb(ctx, request)
	case "youtube":
		return r.youtube(ctx, request)
	case providerNotion:
		return r.notion(ctx, request)
	case providerResend, providerSlack, providerDiscord, providerTwilio, providerCloudinary, providerOpenAI, providerGoogleCalendar, providerGoogleDrive, providerPayPal:
		return r.misc(ctx, request)
	case "s3", "r2":
		return r.objects(ctx, request)
	default:
		return platform.ActionResult{}, &UnknownProviderError{Provider: request.Provider}
	}
}

func (r *Registry) github(ctx context.Context, q platform.ActionRequest) (platform.ActionResult, error) {
	parts := strings.SplitN(queryValue(q.Input, "repo", "golang/go"), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	endpoint := "https://api.github.com/repos/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1]) + "/releases?per_page=10"
	payload, _, err := r.request(ctx, http.MethodGet, endpoint, merge(header(r.lookup("GITHUB_TOKEN")), map[string]string{"X-GitHub-Api-Version": "2022-11-28"}), nil)
	if err != nil {
		return platform.ActionResult{}, err
	}
	var releases []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		URL  string `json:"html_url"`
	}
	if err := decode(payload, &releases); err != nil {
		return platform.ActionResult{}, err
	}
	result := platform.ActionResult{Summary: "github releases"}
	for _, release := range releases {
		result.Items = append(result.Items, platform.Item{ID: strconv.FormatInt(release.ID, 10), Title: release.Name, URL: release.URL})
	}
	return result, nil
}

func (r *Registry) shopify(ctx context.Context, q platform.ActionRequest) (platform.ActionResult, error) {
	domain := strings.TrimSpace(r.lookup("SHOPIFY_STORE_DOMAIN"))
	if !strings.HasSuffix(domain, ".myshopify.com") || strings.Count(domain, ".") != 2 {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	query := `{"query":"query { shop { currencyCode } products(first: 10) { edges { node { id title description variants(first: 10) { edges { node { id price inventoryQuantity } } } } } } }"}`
	payload, _, err := r.request(ctx, http.MethodPost, "https://"+domain+"/admin/api/2026-10/graphql.json", map[string]string{"X-Shopify-Access-Token": r.lookup(shopifyAccessTokenEnv), contentTypeHeader: jsonContentType}, strings.NewReader(query))
	if err != nil {
		return platform.ActionResult{}, err
	}
	var response struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
		Data struct {
			Shop struct {
				CurrencyCode string `json:"currencyCode"`
			} `json:"shop"`
			Products struct {
				Edges []struct {
					Node struct {
						ID, Title, Description, CurrencyCode string
						Variants                             struct {
							Edges []struct {
								Node struct {
									ID, Price string
									Inventory int `json:"inventoryQuantity"`
								}
							} `json:"edges"`
						}
					} `json:"node"`
				} `json:"edges"`
			} `json:"products"`
		} `json:"data"`
	}
	if err := decode(payload, &response); err != nil {
		return platform.ActionResult{}, err
	}
	if len(response.Errors) > 0 {
		return platform.ActionResult{}, platform.ErrUpstream
	}
	result := platform.ActionResult{Summary: "shopify products"}
	for _, edge := range response.Data.Products.Edges {
		currency := response.Data.Shop.CurrencyCode
		if !supportedCurrency(currency) {
			return platform.ActionResult{}, platform.ErrUpstream
		}
		product := platform.Product{ID: "live-shopify-" + edge.Node.ID, Title: edge.Node.Title, Description: edge.Node.Description, Currency: currency, Source: "shopify", ExternalID: edge.Node.ID, Mode: platform.Live}
		if len(edge.Node.Variants.Edges) > 0 {
			variant := edge.Node.Variants.Edges[0].Node
			product.ID = "live-shopify-" + variant.ID
			amount, parseErr := parseMinor(variant.Price)
			if parseErr != nil {
				return platform.ActionResult{}, parseErr
			}
			product.AmountMinor = amount
			product.Stock = variant.Inventory
		}
		result.Products = append(result.Products, product)
		result.Items = append(result.Items, platform.Item{ID: product.ID, Title: product.Title, Subtitle: product.Currency, URL: ""})
	}
	return result, nil
}

func parseMinor(value string) (int64, error) {
	if value == "" || strings.HasPrefix(value, "-") {
		return 0, platform.ErrInvalidInput
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" || (len(parts) == 2 && len(parts[1]) > 2) {
		return 0, platform.ErrInvalidInput
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 || whole > (1<<63-1)/100 {
		return 0, platform.ErrInvalidInput
	}
	fraction := int64(0)
	if len(parts) == 2 && parts[1] != "" {
		fraction, err = strconv.ParseInt(parts[1]+strings.Repeat("0", 2-len(parts[1])), 10, 64)
	}
	if err != nil || whole*100 > (1<<63-1)-fraction {
		return 0, platform.ErrInvalidInput
	}
	return whole*100 + fraction, nil
}

func supportedCurrency(currency string) bool {
	return currency == "USD" || currency == "EUR" || currency == "GBP"
}
func merge(left, right map[string]string) map[string]string {
	result := map[string]string{}
	for key, value := range left {
		result[key] = value
	}
	for key, value := range right {
		result[key] = value
	}
	return result
}
