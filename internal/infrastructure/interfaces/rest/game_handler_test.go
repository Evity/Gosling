package rest_test

import (
	"GList/internal/app"
	"GList/internal/application/dto"
	"GList/internal/infrastructure/config"
	"GList/internal/infrastructure/interfaces/rest"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func gameRouter() *gin.Engine {
	router := gin.New()
	application := app.NewApp(config.DefaultConfig())
	application.GameHandler.RegisterRoutes(router.Group("/api/v1"))
	return router
}

func TestOversizedPageReturnsBadRequest(t *testing.T) {
	for _, route := range []string{"/api/v1/games", "/api/v1/games/on-sale"} {
		t.Run(route, func(t *testing.T) {
			// Given
			router := gameRouter()
			req := httptest.NewRequest(http.MethodGet, route+"?page=9223372036854775807&page_size=100", nil)
			response := httptest.NewRecorder()

			// When
			router.ServeHTTP(response, req)

			// Then
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s; want 400", response.Code, response.Body.String())
			}
			var apiError rest.ErrorResponse
			if err := json.Unmarshal(response.Body.Bytes(), &apiError); err != nil {
				t.Fatal(err)
			}
			if apiError.Code != "INVALID_REQUEST" {
				t.Fatalf("error code=%q; want INVALID_REQUEST", apiError.Code)
			}
		})
	}
}

func TestCreateThenQueryUsesCurrentMemoryWiring(t *testing.T) {
	// Given
	router := gameRouter()
	create := httptest.NewRequest(http.MethodPost, "/api/v1/games", bytes.NewBufferString(`{"id":"one","name":"Sample"}`))
	create.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	router.ServeHTTP(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	query := httptest.NewRequest(http.MethodGet, "/api/v1/games?query=Sample&page_size=1", nil)
	response := httptest.NewRecorder()

	// When
	router.ServeHTTP(response, query)

	// Then
	if response.Code != http.StatusOK {
		t.Fatalf("query status=%d body=%s", response.Code, response.Body.String())
	}
	var page dto.GameListDTO
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Games) != 1 || page.Games[0].ID != "one" {
		t.Fatalf("unexpected page %+v", page)
	}
}
