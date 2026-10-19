package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"GList/internal/application/dto"
	"GList/internal/infrastructure/config"
)

func learningRouter(t *testing.T, dir, token string) *gin.Engine {
	t.Helper()
	router, application := learningApp(t, dir, token)
	t.Cleanup(func() {
		if err := application.Close(); err != nil {
			t.Error(err)
		}
	})
	return router
}

func learningApp(t *testing.T, dir, token string) (*gin.Engine, *App) {
	t.Helper()
	t.Setenv("GOSLING_DATA_DIR", dir)
	t.Setenv("GOSLING_ALLOW_LIVE", "false")
	t.Setenv("GOSLING_ADMIN_TOKEN", token)
	t.Setenv("GOSLING_APP_URL", "http://127.0.0.1:8080")
	t.Setenv("HOST", "127.0.0.1")
	t.Setenv("STRIPE_SECRET_KEY", "")
	t.Setenv("STRIPE_WEBHOOK_SECRET", "")
	gin.SetMode(gin.TestMode)
	a, err := NewLearningApp(config.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	router, err := a.Router()
	if err != nil {
		if closeErr := a.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		t.Fatal(err)
	}
	return router, a
}

func requestLearning(router http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func TestLearningRouterPersistsDemoOrder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	router, application := learningApp(t, dir, "")
	res := requestLearning(router, "POST", "/api/v1/platform/orders", `{"mode":"demo","items":[{"product_id":"demo-hades","quantity":2}]}`, "")
	if res.Code != 201 {
		t.Fatalf("create status=%d body=%s", res.Code, res.Body)
	}
	var order dto.PlatformOrderDTO
	if err := json.Unmarshal(res.Body.Bytes(), &order); err != nil {
		t.Fatal(err)
	}
	if order.AmountMinor != 4998 || order.Status != "pending" {
		t.Fatalf("unexpected order %+v", order)
	}
	res = requestLearning(router, "POST", "/api/v1/platform/orders/"+order.ID+"/demo-pay", "{}", "")
	if res.Code != 200 || !strings.Contains(res.Body.String(), `"status":"paid"`) {
		t.Fatalf("pay=%d %s", res.Code, res.Body)
	}
	if err := application.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := learningRouter(t, dir, "")
	res = requestLearning(reopened, "GET", "/api/v1/platform/orders", "", "")
	if res.Code != 200 || !strings.Contains(res.Body.String(), order.ID) || !strings.Contains(res.Body.String(), `"status":"paid"`) {
		t.Fatalf("restart=%d %s", res.Code, res.Body)
	}
}

func TestLearningRouterAccessAndJSON(t *testing.T) {
	const token = "learning-admin-token"
	router := learningRouter(t, t.TempDir(), token)
	for _, tc := range []struct {
		method, path, body, auth string
		status                   int
	}{
		{"GET", "/health", "", "", 200},
		{"GET", "/api/v1/platform/meta", "", "", 200},
		{"GET", "/api/v1/platform/products", "", "", 401},
		{"GET", "/api/v1/platform/products", "", token, 200},
		{"POST", "/api/v1/platform/integrations/github/run", `{"action":"releases","mode":"live"}`, token, 403},
		{"POST", "/api/v1/platform/products", `{"unexpected":true}`, token, 400},
		{"POST", "/api/v1/platform/import/shopify", `{"mode":"demo"} {}`, token, 400},
		{"POST", "/api/v1/platform/auth/login", `{"mode":"demo","email":"bad","password":"bad"}`, token, 401},
		{"POST", "/api/v1/platform/webhooks/stripe", `{}`, "", 502},
	} {
		res := requestLearning(router, tc.method, tc.path, tc.body, tc.auth)
		if res.Code != tc.status {
			t.Errorf("%s %s: status=%d want=%d body=%s", tc.method, tc.path, res.Code, tc.status, res.Body)
		}
	}
}

func TestGameCatalogRoutesPersistDemoImportAndExposeProvenance(t *testing.T) {
	router := learningRouter(t, filepath.Join(t.TempDir(), "catalog-data"), "")
	search := requestLearning(router, http.MethodGet, "/api/v1/game-catalog/search?mode=demo&query=Starbound", "", "")
	if search.Code != http.StatusOK || !strings.Contains(search.Body.String(), `"provider":"demo"`) {
		t.Fatalf("Demo discovery status=%d body=%s", search.Code, search.Body)
	}
	var candidates dto.CatalogSearchResponseDTO
	if err := json.Unmarshal(search.Body.Bytes(), &candidates); err != nil {
		t.Fatal(err)
	}
	if len(candidates.Candidates) != 1 {
		t.Fatalf("expected one Demo candidate, got %d", len(candidates.Candidates))
	}
	body, err := json.Marshal(dto.CatalogImportRequest{
		Mode: "demo", Provider: "demo", ExternalID: candidates.Candidates[0].ExternalID,
		CandidateRevision: candidates.Candidates[0].CandidateRevision,
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/game-catalog/imports", strings.NewReader(string(body)))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "http-game-import-key-0001")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("import status=%d body=%s", response.Code, response.Body)
	}
	var imported dto.CatalogImportResponseDTO
	if err = json.Unmarshal(response.Body.Bytes(), &imported); err != nil {
		t.Fatal(err)
	}
	detail := requestLearning(router, http.MethodGet, "/api/v1/game-catalog/games/"+imported.GameID+"?mode=demo", "", "")
	if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), `"metric":"demo_sample"`) {
		t.Fatalf("catalog detail did not retain Demo provenance: status=%d body=%s", detail.Code, detail.Body)
	}
	legacy := requestLearning(router, http.MethodGet, "/api/v1/games", "", "")
	if legacy.Code != http.StatusOK || legacy.Header().Get("X-Gosling-Data-Mode") != "demo" {
		t.Fatalf("legacy route contract header missing: status=%d headers=%v", legacy.Code, legacy.Header())
	}
}
