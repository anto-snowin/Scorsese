// Command api is the Scorsese backend HTTP server entrypoint.
//
// Startup sequence (fail-secure): load+validate config -> connect DB -> connect
// Redis -> build router with security middleware -> serve with graceful shutdown.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anto-snowin/scorsese/api/internal/health"
	"github.com/anto-snowin/scorsese/api/internal/middleware"
	"github.com/anto-snowin/scorsese/api/internal/platform/cache"
	"github.com/anto-snowin/scorsese/api/internal/platform/config"
	"github.com/anto-snowin/scorsese/api/internal/platform/database"
	"github.com/anto-snowin/scorsese/api/internal/platform/logging"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		// Fail securely: do not boot with invalid/missing configuration.
		return err
	}

	logger := logging.New(cfg.LogLevel)
	logger.Info("starting scorsese api", "config", cfg.String())

	ctx := context.Background()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer db.Close()
	logger.Info("connected to postgres")

	redis, err := cache.Connect(ctx, cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("redis: %w", err)
	}
	defer func() { _ = redis.Close() }()
	logger.Info("connected to redis")

	healthHandler := &health.Handler{DB: db, Redis: redis}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthHandler.Live)
	mux.HandleFunc("GET /readyz", healthHandler.Ready)

	handler := middleware.Chain(mux,
		middleware.RequestID,
		middleware.Recover(logger),
		middleware.AccessLog(logger),
		middleware.SecureHeaders(cfg.IsProduction()),
		middleware.CORS(cfg.CORSOrigins),
	)

	srv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.HTTPHost, cfg.HTTPPort),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MiB request header limit
	}

	// Graceful shutdown on SIGINT/SIGTERM.
	shutdownErr := make(chan error, 1)
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
		<-stop
		logger.Info("shutdown signal received")
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdownErr <- srv.Shutdown(shutCtx)
	}()

	logger.Info("http server listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server: %w", err)
	}
	return <-shutdownErr
}
