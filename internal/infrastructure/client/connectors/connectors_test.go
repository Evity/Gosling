package connectors

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"GList/internal/domain/platform"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type fakeSupabase struct{}

func (fakeSupabase) Catalog() []platform.Provider {
	return []platform.Provider{{ID: "supabase", Name: "Remote Supabase", RequiredEnv: []string{"SUPABASE_URL"}, Actions: []platform.Action{{ID: "remote", Fields: []platform.InputField{{Key: "table"}}}}}}
}
func (fakeSupabase) Execute(context.Context, platform.ActionRequest) (platform.ActionResult, error) {
	return platform.ActionResult{Summary: "delegated"}, nil
}

func TestCatalogAndDemoExecution(t *testing.T) {
	lookup := func(key string) string {
		if key == "TMDB_API_KEY" {
			return "configured"
		}
		return ""
	}
	r := New(Options{LookupEnv: lookup})
	if len(r.Catalog()) != 19 {
		t.Fatalf("unexpected catalog size")
	}
	result, err := r.Execute(context.Background(), platform.ActionRequest{Provider: "github", Action: "releases", Mode: platform.Demo})
	if err != nil || len(result.Items) != 1 {
		t.Fatalf("demo result: %#v %v", result, err)
	}
	for _, provider := range r.Catalog() {
		for _, action := range provider.Actions {
			if provider.ID == "discord" && action.ID == "notify" {
				if len(action.Fields) != 1 || action.Fields[0].Key != "message" {
					t.Fatalf("discord notify catalog fields = %#v", action.Fields)
				}
			}
		}
	}
}

func TestGitHubLiveProjectsResponse(t *testing.T) {
	client := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "api.github.com" || req.URL.Path != "/repos/golang/go/releases" {
			t.Fatalf("request %s", req.URL.String())
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("[]")), Header: make(http.Header)}, nil
	})}
	lookup := func(key string) string {
		if key == "GITHUB_TOKEN" {
			return "token"
		}
		return ""
	}
	if _, err := New(Options{HTTPClient: client, LookupEnv: lookup}).Execute(context.Background(), platform.ActionRequest{Provider: "github", Action: "releases", Mode: platform.Live}); err != nil {
		t.Fatal(err)
	}
}

func TestGitHubPublicLiveWithoutToken(t *testing.T) {
	for _, provider := range New(Options{}).Catalog() {
		if provider.ID == providerGitHub && (provider.Configuration != "public" || len(provider.RequiredEnv) != 0 || len(provider.MissingEnv) != 0 || len(provider.Actions[0].RequiredEnv) != 0) {
			t.Fatalf("public GitHub must not require credentials: %+v", provider)
		}
	}
	client := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Authorization") != "" {
			t.Fatalf("public request sent authorization")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("[]")), Header: make(http.Header)}, nil
	})}
	if _, err := New(Options{HTTPClient: client}).Execute(context.Background(), platform.ActionRequest{Provider: "github", Action: "releases", Mode: platform.Live}); err != nil {
		t.Fatal(err)
	}
}

func TestShopifyGraphQLRequestShape(t *testing.T) {
	client := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "store.myshopify.com" || req.URL.Path != "/admin/api/2026-10/graphql.json" || req.Header.Get("X-Shopify-Access-Token") != "secret" {
			t.Fatalf("shopify request shape: %s", req.URL.String())
		}
		payload, readErr := io.ReadAll(req.Body)
		if readErr != nil {
			t.Fatal(readErr)
		}
		query := string(payload)
		if !strings.Contains(query, "shop { currencyCode }") || strings.Contains(query, "node { id title description currencyCode") {
			t.Fatalf("invalid Shopify currency query: %s", query)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":{"shop":{"currencyCode":"EUR"},"products":{"edges":[]}}}`)), Header: make(http.Header)}, nil
	})}
	lookup := func(key string) string {
		values := map[string]string{"SHOPIFY_STORE_DOMAIN": "store.myshopify.com", "SHOPIFY_ACCESS_TOKEN": "secret"}
		return values[key]
	}
	if _, err := New(Options{HTTPClient: client, LookupEnv: lookup}).Execute(context.Background(), platform.ActionRequest{Provider: "shopify", Action: "products", Mode: platform.Live}); err != nil {
		t.Fatal(err)
	}
}

func TestS3SignatureHeadersIncludeRegion(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://bucket.s3.eu-west-1.amazonaws.com/?list-type=2&max-keys=10", nil)
	if err != nil {
		t.Fatal(err)
	}
	signV4(req, "access", "secret", "eu-west-1", "s3")
	if req.Header.Get("x-amz-date") == "" || req.Header.Get("x-amz-content-sha256") == "" {
		t.Fatal("missing SigV4 headers")
	}
	if !strings.Contains(req.Header.Get("Authorization"), "/eu-west-1/s3/aws4_request") {
		t.Fatalf("region missing from signature: %s", req.Header.Get("Authorization"))
	}
}

func TestParseMinorRejectsUnsafeMoney(t *testing.T) {
	for _, value := range []string{"", "-1.00", "1.001", "92233720368547758.08", "1.2.3"} {
		if _, err := parseMinor(value); err == nil {
			t.Fatalf("accepted invalid amount %q", value)
		}
	}
	for value, want := range map[string]int64{"0": 0, "1.2": 120, "19.99": 1999} {
		got, err := parseMinor(value)
		if err != nil || got != want {
			t.Fatalf("parseMinor(%q) = %d, %v", value, got, err)
		}
	}
}

func TestNotionProjectsTopLevelAndTitlePropertyOnly(t *testing.T) {
	client := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"results":[{"id":"p","url":"u","properties":{"Name":{"type":"title","title":[{"plain_text":"Page "},{"plain_text":"Title"}]},"Body":{"type":"rich_text","rich_text":[{"plain_text":"do not use"}]} }},{"id":"d","url":"u2","title":[{"plain_text":"Data "},{"plain_text":"Source"}],"properties":{}}]}`)), Header: make(http.Header)}, nil
	})}
	lookup := func(key string) string {
		if key == "NOTION_API_KEY" {
			return "secret"
		}
		return ""
	}
	result, err := New(Options{HTTPClient: client, LookupEnv: lookup}).Execute(context.Background(), platform.ActionRequest{Provider: "notion", Action: "search", Mode: platform.Live})
	if err != nil || len(result.Items) != 2 || result.Items[0].Title != "Page Title" || result.Items[1].Title != "Data Source" {
		t.Fatalf("notion titles: %#v %v", result, err)
	}
}

func TestUnknownAndMissingConfiguration(t *testing.T) {
	r := New(Options{})
	if _, err := r.Execute(context.Background(), platform.ActionRequest{Provider: "missing", Action: "x", Mode: platform.Demo}); err == nil {
		t.Fatal("unknown provider accepted")
	}
	if _, err := r.Execute(context.Background(), platform.ActionRequest{Provider: "tmdb", Action: "popular", Mode: platform.Live}); err != platform.ErrNotConfigured {
		t.Fatalf("missing env error = %v", err)
	}
}

func TestSupabaseCatalogUsesRemoteMetadataAndDelegates(t *testing.T) {
	r := New(Options{Supabase: fakeSupabase{}, LookupEnv: func(key string) string {
		if key == "SUPABASE_URL" {
			return "url"
		}
		return ""
	}})
	providers := r.Catalog()
	var supabase platform.Provider
	for _, provider := range providers {
		if provider.ID == "supabase" {
			supabase = provider
		}
	}
	if supabase.Name != "Remote Supabase" || supabase.Configuration != "configured" || len(supabase.Actions) != 1 {
		t.Fatalf("remote metadata not projected: %#v", supabase)
	}
	result, err := r.Execute(context.Background(), platform.ActionRequest{Provider: "supabase", Action: "remote", Mode: platform.Live})
	if err != nil || result.Summary != "delegated" {
		t.Fatalf("delegation failed: %#v %v", result, err)
	}
}
