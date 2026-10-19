package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"GList/internal/app"
	"GList/internal/infrastructure/config"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "Configuration file path")
	flag.Parse()
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Printf("Configuration file unavailable, using defaults: %v", err)
		cfg = config.DefaultConfig()
	}
	switch cfg.Server.Mode {
	case gin.DebugMode, gin.ReleaseMode, gin.TestMode:
		gin.SetMode(cfg.Server.Mode)
	default:
		log.Fatal("Invalid server mode")
	}
	application, err := app.NewLearningApp(cfg)
	if err != nil {
		log.Fatalf("Initialize learning workspace: %v", err)
	}
	router, err := application.Router()
	if err != nil {
		if closeErr := application.Close(); closeErr != nil {
			log.Printf("Close game catalog stores after router error: %v", closeErr)
		}
		log.Fatalf("Initialize HTTP routes: %v", err)
	}
	port := cfg.Server.Port
	if port == "" {
		port = "8080"
	}
	address := net.JoinHostPort(config.ServerHost(cfg), port)
	server := &http.Server{Addr: address, Handler: router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second}
	go func() {
		log.Printf("Gosling learning workspace listening on http://%s", address)
		if listenErr := server.ListenAndServe(); listenErr != nil && listenErr != http.ErrServerClosed {
			log.Fatalf("HTTP server: %v", listenErr)
		}
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	<-signals
	signal.Stop(signals)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err = server.Shutdown(ctx); err != nil {
		if closeErr := application.Close(); closeErr != nil {
			log.Printf("Close game catalog stores after shutdown error: %v", closeErr)
		}
		log.Fatalf("HTTP shutdown: %v", err)
	}
	if err = application.Close(); err != nil {
		log.Printf("Close game catalog stores: %v", err)
	}
	log.Println("Gosling server exited")
}
