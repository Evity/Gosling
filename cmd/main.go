package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"GList/internal/app"
	"GList/internal/infrastructure/config"

	"github.com/gin-gonic/gin"
)

func main() {
	// 命令行参数
	configPath := flag.String("config", "configs/config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Printf("Warning: Failed to load config from %s: %v, using defaults", *configPath, err)
		cfg = config.DefaultConfig()
	}

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 创建应用实例
	application := app.NewApp(cfg)

	// 创建路由
	r := gin.Default()

	// 静态文件服务
	r.Static("/static", "./web/static")

	// 首页 - 返回前端页面
	r.GET("/", func(c *gin.Context) {
		c.File("./web/templates/index.html")
	})

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 注册游戏路由
		application.GameHandler.RegisterRoutes(api)

		// API 信息
		api.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"name":    "Gosling API",
				"version": "1.0.0",
				"endpoints": []string{
					"GET /api/v1/games",
					"GET /api/v1/games/:id",
					"POST /api/v1/games",
					"PUT /api/v1/games/:id",
					"DELETE /api/v1/games/:id",
					"PUT /api/v1/games/:id/price",
					"POST /api/v1/games/:id/sync",
					"GET /api/v1/games/on-sale",
					"GET /api/v1/games/top-rated",
				},
			})
		})
	}

	// Prometheus 指标端点
	r.GET("/metrics", func(c *gin.Context) {
		c.String(http.StatusOK, "# Metrics endpoint (TODO: integrate Prometheus)")
	})

	// 获取端口
	port := cfg.Server.Port
	if port == "" {
		port = "8080"
	}

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// 启动服务器
	go func() {
		log.Printf("🚀 Gosling server starting on http://localhost:%s", port)
		log.Printf("🌐 Frontend: http://localhost:%s/", port)
		log.Printf("📖 API docs: http://localhost:%s/api/v1/", port)
		log.Printf("❤️  Health check: http://localhost:%s/health", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
