package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/zap"

	"teleport-it/internal/api"
	"teleport-it/internal/services/cache"
	"teleport-it/internal/services/logger"
	"teleport-it/internal/utils"
)

func main() {

	envPaths := []string{
		".env",
		filepath.Join("..", ".env"),
		filepath.Join("..", "..", ".env"),
	}

	envLoaded := false
	for _, envPath := range envPaths {
		if err := godotenv.Load(envPath); err == nil {
			envLoaded = true
			break
		}
	}

	if !envLoaded {
	}

	if err := logger.Init(); err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}

	logger := logger.GetLogger()

	if err := cache.Init(logger); err != nil {
		logger.Warn("Cache initialization warning", zap.Error(err))
	}

	maxPayloadSize := utils.GetMaxPayloadSize(logger)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/load-optimizer/optimize", func(w http.ResponseWriter, r *http.Request) {
		api.OptimizerHandler(w, r, logger, maxPayloadSize)
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"UP"}`))
	})

	port := os.Getenv("PORT")
	if port == "" {
		logger.Info("PORT is not set, using default port 8080")
		port = "8080"
	} else {
		logger.Info("PORT is set to", zap.String("port", port))
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	go func() {

		logger.Info("Server is starting at port:" + port)
		if err := server.ListenAndServe(); err != nil {
			logger.Fatal("Failed to start server", zap.Error(err))
			os.Exit(1)
		}

	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	logger.Info("Server is shutting down")
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Failed to shutdown server", zap.Error(err))
		os.Exit(1)
	}

	logger.Info("Server shutdown gracefully")
	os.Exit(0)
}
