package app

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"GList/internal/infrastructure/config"
	"GList/internal/infrastructure/interfaces/rest"
	"GList/internal/infrastructure/observability"
)

func (a *App) Router() (*gin.Engine, error) {
	settings, err := config.LearningSettings(a.Config)
	if err != nil {
		return nil, err
	}
	if a.PlatformHandler == nil || a.GameCatalogHandler == nil || a.SupabaseAuth == nil || a.FilesHandler == nil {
		return nil, fmt.Errorf("learning modules are not initialized")
	}
	router := gin.New()
	metrics := observability.NewHTTPMetrics()
	router.Use(gin.Logger(), gin.Recovery(), metrics.Middleware())
	if err = router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "mode": "learning", "time": time.Now().UTC().Format(time.RFC3339)})
	})
	router.GET("/metrics", metrics.Serve)
	a.PlatformHandler.RegisterWebhooks(router)
	api := router.Group("/api/v1")
	api.GET("/platform/meta", a.PlatformHandler.Meta)
	api.Use(rest.LearningAccess(settings.AdminToken, settings.AppURL), a.SupabaseAuth.SessionMiddleware())
	a.GameHandler.RegisterRoutes(api)
	a.GameCatalogHandler.RegisterRoutes(api)
	a.PlatformHandler.RegisterRoutes(api)
	a.SupabaseAuth.RegisterRoutes(api)
	a.FilesHandler.RegisterRoutes(api)
	api.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"name": "Gosling Learning Workspace", "modules": []string{"games", "integrations", "commerce", "billing", "notifications", "ai", "supabase", "files", "activity"}})
	})
	directory := filepath.Join("web", "frontend", "dist")
	router.Static("/assets", filepath.Join(directory, "assets"))
	serveIndex := func(c *gin.Context) {
		content, readErr := fs.ReadFile(os.DirFS(directory), "index.html")
		if readErr != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": "FRONTEND_NOT_BUILT", "message": "Build the frontend with make frontend-build; API endpoints remain available"})
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "text/html; charset=utf-8", content)
	}
	router.GET("/", serveIndex)
	router.NoRoute(func(c *gin.Context) {
		if c.Request.Method == http.MethodGet && !strings.HasPrefix(c.Request.URL.Path, "/api/") && !strings.HasPrefix(c.Request.URL.Path, "/assets/") {
			serveIndex(c)
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"code": "NOT_FOUND", "message": "Route not found"})
	})
	return router, nil
}
