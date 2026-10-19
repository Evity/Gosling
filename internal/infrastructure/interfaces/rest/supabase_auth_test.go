package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"GList/internal/application/platformauth"
	"GList/internal/domain/platform"
	"github.com/gin-gonic/gin"
)

type authGatewayStub struct {
	identity  platform.AuthIdentity
	loginErr  error
	logoutErr error
}

func (g authGatewayStub) Login(context.Context, string, string) (platform.AuthIdentity, error) {
	return g.identity, g.loginErr
}
func (g authGatewayStub) Logout(context.Context, string) error { return g.logoutErr }

func newAuthHandler(gateway platform.AuthGateway, allowLive bool, options platformauth.Options) *SupabaseAuthHandler {
	return NewSupabaseAuthHandler(platformauth.New(gateway, allowLive, options))
}

func TestDemoLoginCookieResponseDoesNotLeakToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := newAuthHandler(nil, false, platformauth.Options{})
	handler.RegisterRoutes(router.Group("/api/v1"))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/auth/login", strings.NewReader(`{"mode":"demo","email":"learner@example.test","password":"demo-password"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusOK || strings.Contains(res.Body.String(), "demo-token") || strings.Contains(res.Body.String(), "password") {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var body map[string]any
	if json.Unmarshal(res.Body.Bytes(), &body) != nil || body["authenticated"] != true {
		t.Fatalf("body=%s", res.Body.String())
	}
}

func TestEmptySessionIsUnauthenticatedDemo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := newAuthHandler(nil, false, platformauth.Options{})
	handler.RegisterRoutes(router.Group("/api/v1"))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/platform/auth/session", nil))
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"authenticated":false`) || !strings.Contains(res.Body.String(), `"mode":"demo"`) {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestSessionExpiryBetweenMiddlewareAndHandlerReturnsAnonymous(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Unix(100, 0)
	handler := newAuthHandler(nil, false, platformauth.Options{
		Now:         func() time.Time { return now },
		IDGenerator: func() (string, error) { return "sid", nil },
	})
	session, err := handler.service.Login(context.Background(), platformauth.LoginInput{Mode: platform.Demo, Email: "learner@example.test", Password: "demo-password"})
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(handler.SessionMiddleware(), func(c *gin.Context) {
		now = session.ExpiresAt
		c.Next()
	})
	handler.RegisterRoutes(router.Group("/api/v1"))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/platform/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: session.ID})
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"authenticated":false`) {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestLoginDoesNotIssueCookieWhenSessionIDFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := newAuthHandler(nil, false, platformauth.Options{IDGenerator: func() (string, error) { return "", errSessionID }})
	router := gin.New()
	handler.RegisterRoutes(router.Group("/api/v1"))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/auth/login", strings.NewReader(`{"mode":"demo","email":"learner@example.test","password":"demo-password"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || len(res.Result().Cookies()) != 0 {
		t.Fatalf("status=%d cookies=%v body=%s", res.Code, res.Result().Cookies(), res.Body.String())
	}
}

func TestLogoutSurfacesRemoteFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := newAuthHandler(authGatewayStub{identity: platform.AuthIdentity{ID: "uid", Email: "user@example.test", AccessToken: "jwt", ExpiresIn: 3600}, logoutErr: errors.New("upstream")}, true, platformauth.Options{IDGenerator: func() (string, error) { return "sid", nil }})
	if _, err := handler.service.Login(context.Background(), platformauth.LoginInput{Mode: platform.Live, Email: "user@example.test", Password: "password"}); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	handler.RegisterRoutes(router.Group("/api/v1"))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "sid"})
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusBadGateway || !strings.Contains(res.Body.String(), "REMOTE_LOGOUT_FAILED") || len(res.Result().Cookies()) == 0 || res.Result().Cookies()[0].MaxAge != -1 {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
}

var errSessionID = errors.New("random unavailable")
