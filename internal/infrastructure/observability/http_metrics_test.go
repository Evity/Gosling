package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMetricsUseRouteAndBoundedMethod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := NewHTTPMetrics()
	router := gin.New()
	router.Use(m.Middleware())
	router.GET("/items/:id", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/metrics", m.Serve)
	for _, path := range []string{"/items/secret-one", "/items/secret-two"} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("CUSTOM", "/unknown", nil))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := res.Body.String()
	if res.Code != 200 || !strings.Contains(body, `method="GET",route="/items/:id",status="200"} 2`) || !strings.Contains(body, `method="OTHER",route="unmatched"`) || strings.Contains(body, "secret-one") {
		t.Fatalf("unexpected metrics: %s", body)
	}
}
