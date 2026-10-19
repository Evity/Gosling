package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"GList/internal/infrastructure/config"
)

const fixtureAccessToken = "fixture.access.token"

func authFlowRouter(t *testing.T, upstream string) http.Handler {
	t.Helper()
	t.Setenv("GOSLING_DATA_DIR", t.TempDir())
	t.Setenv("GOSLING_ALLOW_LIVE", "true")
	t.Setenv("GOSLING_ADMIN_TOKEN", "")
	t.Setenv("GOSLING_APP_URL", "http://127.0.0.1:8080")
	t.Setenv("HOST", "127.0.0.1")
	t.Setenv("STRIPE_SECRET_KEY", "")
	t.Setenv("STRIPE_WEBHOOK_SECRET", "")
	t.Setenv("SUPABASE_URL", upstream)
	t.Setenv("SUPABASE_PUBLISHABLE_KEY", "sb_publishable_fixture")
	t.Setenv("SUPABASE_ACCESS_TOKEN", "")
	application, err := NewLearningApp(config.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	router, err := application.Router()
	if err != nil {
		if closeErr := application.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := application.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	return router
}

func loginAuthFlow(t *testing.T, router http.Handler) *http.Cookie {
	t.Helper()
	res := requestLearning(router, http.MethodPost, "/api/v1/platform/auth/login", `{"mode":"live","email":"fixture@example.test","password":"fixture-password"}`, "")
	if res.Code != http.StatusOK {
		t.Fatalf("fixture login status=%d", res.Code)
	}
	cookies := res.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly {
		t.Fatal("expected one HttpOnly session cookie")
	}
	if strings.Contains(res.Body.String(), fixtureAccessToken) || strings.Contains(res.Body.String(), "refresh_token") {
		t.Fatal("login response exposed a credential")
	}
	return cookies[0]
}

func writeAuthFixture(t *testing.T, w http.ResponseWriter, expiresIn int) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(map[string]any{
		"access_token": fixtureAccessToken,
		"expires_in":   expiresIn,
		"user":         map[string]string{"id": "fixture-user", "email": "fixture@example.test"},
	})
	if err != nil {
		t.Errorf("write auth fixture: %v", err)
	}
}

func TestAuthFlowInjectsLiveUserTokenIntoConnector(t *testing.T) {
	var authorized atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/v1/token":
			writeAuthFixture(t, w, 3600)
		case "/auth/v1/user":
			authorized.Store(r.Header.Get("Authorization") == "Bearer "+fixtureAccessToken && r.Header.Get("apikey") == "sb_publishable_fixture")
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]string{"id": "fixture-user", "email": "fixture@example.test"}); err != nil {
				t.Errorf("write profile fixture: %v", err)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	router := authFlowRouter(t, upstream.URL)
	cookie := loginAuthFlow(t, router)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/integrations/supabase/run", strings.NewReader(`{"mode":"live","action":"profile"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK || !authorized.Load() || !strings.Contains(res.Body.String(), "fixture-user") {
		t.Fatalf("live connector did not receive the authenticated session: status=%d", res.Code)
	}
	if strings.Contains(res.Body.String(), fixtureAccessToken) {
		t.Fatal("connector response exposed access token")
	}
}

func TestAuthFlowClearsLocalSessionWhenRemoteLogoutFails(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/v1/token" {
			writeAuthFixture(t, w, 3600)
			return
		}
		http.Error(w, "fixture upstream unavailable", http.StatusBadGateway)
	}))
	defer upstream.Close()
	router := authFlowRouter(t, upstream.URL)
	cookie := loginAuthFlow(t, router)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/auth/logout", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	cleared := res.Result().Cookies()
	if res.Code != http.StatusBadGateway || !strings.Contains(res.Body.String(), "REMOTE_LOGOUT_FAILED") || len(cleared) != 1 || cleared[0].MaxAge >= 0 {
		t.Fatalf("logout did not report remote failure with cleared cookie: status=%d", res.Code)
	}
	check := httptest.NewRequest(http.MethodGet, "/api/v1/platform/auth/session", nil)
	check.AddCookie(cookie)
	session := httptest.NewRecorder()
	router.ServeHTTP(session, check)
	if session.Code != http.StatusOK || !strings.Contains(session.Body.String(), `"authenticated":false`) {
		t.Fatal("old local session remained authorized")
	}
}

func TestAuthFlowRejectsNonPositiveLiveTokenExpiry(t *testing.T) {
	for _, expiry := range []int{0, -1} {
		t.Run(map[int]string{0: "missing", -1: "negative"}[expiry], func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { writeAuthFixture(t, w, expiry) }))
			defer upstream.Close()
			router := authFlowRouter(t, upstream.URL)

			res := requestLearning(router, http.MethodPost, "/api/v1/platform/auth/login", `{"mode":"live","email":"fixture@example.test","password":"fixture-password"}`, "")

			if res.Code != http.StatusBadGateway || len(res.Result().Cookies()) != 0 {
				t.Fatalf("invalid expiry issued a session: status=%d", res.Code)
			}
		})
	}
}
