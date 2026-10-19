package rest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLearningAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const token = "learning-test-token"
	for _, tc := range []struct {
		name, method, auth, origin, media string
		status                            int
	}{
		{"no token", "GET", "", "", "", 401},
		{"raw token rejected", "GET", token, "", "", 401},
		{"read", "GET", "Bearer " + token, "", "", 200},
		{"same origin", "POST", "Bearer " + token, "https://learning.example", learningJSONContentType, 200},
		{"vite origin", "POST", "Bearer " + token, "http://localhost:3000", learningJSONContentType, 200},
		{"foreign origin", "POST", "Bearer " + token, "https://evil.example", learningJSONContentType, 403},
		{"text rejected", "POST", "Bearer " + token, "", "text/plain", 415},
		{"no media rejected", "POST", "Bearer " + token, "", "", 415},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.Use(LearningAccess(token, "https://learning.example"))
			router.Any("/test", func(c *gin.Context) { c.Status(http.StatusOK) })
			req := httptest.NewRequest(tc.method, "/test", strings.NewReader("{}"))
			req.Header.Set("Authorization", tc.auth)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Content-Type", tc.media)
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.status, res.Body)
			}
		})
	}
}

func TestEmptyDeleteStillChecksOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(LearningAccess("", "http://localhost:8080"))
	router.DELETE("/test", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for _, tc := range []struct {
		origin string
		status int
	}{{"", 204}, {"https://evil.example", 403}} {
		req := httptest.NewRequest(http.MethodDelete, "/test", nil)
		req.Header.Set("Origin", tc.origin)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != tc.status {
			t.Fatalf("origin=%q status=%d want=%d", tc.origin, res.Code, tc.status)
		}
	}
}
