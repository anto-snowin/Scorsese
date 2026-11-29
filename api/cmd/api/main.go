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

	"github.com/anto-snowin/scorsese/api/internal/admin"
	"github.com/anto-snowin/scorsese/api/internal/audit"
	"github.com/anto-snowin/scorsese/api/internal/auth"
	"github.com/anto-snowin/scorsese/api/internal/authz"
	"github.com/anto-snowin/scorsese/api/internal/bookings"
	"github.com/anto-snowin/scorsese/api/internal/events"
	"github.com/anto-snowin/scorsese/api/internal/health"
	"github.com/anto-snowin/scorsese/api/internal/payments"
	"github.com/anto-snowin/scorsese/api/internal/recommendations"
	"github.com/anto-snowin/scorsese/api/internal/middleware"
	"github.com/anto-snowin/scorsese/api/internal/platform/cache"
	"github.com/anto-snowin/scorsese/api/internal/platform/config"
	"github.com/anto-snowin/scorsese/api/internal/platform/database"
	"github.com/anto-snowin/scorsese/api/internal/platform/logging"
	"github.com/anto-snowin/scorsese/api/internal/seatintelligence"
	"github.com/anto-snowin/scorsese/api/internal/venues"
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
		return err // fail securely on invalid/missing config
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

	// Wire domain services.
	auditLog := audit.New(db.Pool, logger)
	authRepo := auth.NewPgRepository(db.Pool)
	authSvc := auth.NewService(authRepo, auditLog, cfg.SessionTTL)
	authHandler := auth.NewHandler(authSvc, cfg.SessionCookieName, cfg.CookieSecure(), cfg.SessionTTL)
	guard := authz.NewMiddleware(authSvc, cfg.SessionCookieName)
	adminHandler := admin.NewHandler(db.Pool)
	venuesHandler := venues.NewHandler(venues.NewService(venues.NewRepository(db.Pool)))
	eventsSvc := events.NewService(events.NewRepository(db.Pool))
	eventsHandler := events.NewHandler(eventsSvc)
	seatIntelSvc := seatintelligence.NewService(seatintelligence.NewRepository(db.Pool))
	seatIntelHandler := seatintelligence.NewHandler(seatIntelSvc)
	recsHandler := recommendations.NewHandler(recommendations.NewService(eventsSvc, seatIntelSvc))

	paymentProvider := payments.NewMockProvider(cfg.PaymentWebhookSecret)
	bookingsRepo := bookings.NewRepository(db.Pool)
	bookingsSvc := bookings.NewService(bookingsRepo, paymentProvider, auditLog)
	bookingsHandler := bookings.NewHandler(bookingsSvc)

	healthHandler := &health.Handler{DB: db, Redis: redis}

	// Rate limiters (per client IP).
	authLimiter := middleware.NewRateLimiter(redis.Client, 10, time.Minute, "auth")

	mux := http.NewServeMux()

	// Health.
	mux.HandleFunc("GET /healthz", healthHandler.Live)
	mux.HandleFunc("GET /readyz", healthHandler.Ready)

	// Auth (rate-limited).
	mux.Handle("POST /api/v1/auth/register", authLimiter.Middleware(http.HandlerFunc(authHandler.Register)))
	mux.Handle("POST /api/v1/auth/login", authLimiter.Middleware(http.HandlerFunc(authHandler.Login)))
	mux.HandleFunc("POST /api/v1/auth/logout", authHandler.Logout)

	// Authenticated user.
	mux.Handle("GET /api/v1/me", guard.RequireAuth(http.HandlerFunc(authHandler.Me)))

	// Booking (all authenticated; row-level locking prevents double-booking).
	mux.Handle("POST /api/v1/schedules/{id}/holds", guard.RequireAuth(http.HandlerFunc(bookingsHandler.CreateHold)))
	mux.Handle("DELETE /api/v1/holds/{id}", guard.RequireAuth(http.HandlerFunc(bookingsHandler.ReleaseHold)))
	mux.Handle("POST /api/v1/bookings", guard.RequireAuth(http.HandlerFunc(bookingsHandler.CreateBooking)))
	mux.Handle("POST /api/v1/bookings/{id}/pay", guard.RequireAuth(http.HandlerFunc(bookingsHandler.Pay)))
	mux.Handle("GET /api/v1/me/bookings", guard.RequireAuth(http.HandlerFunc(bookingsHandler.ListMine)))
	mux.Handle("GET /api/v1/bookings/{id}", guard.RequireAuth(http.HandlerFunc(bookingsHandler.Get)))

	// Public catalog reads.
	mux.HandleFunc("GET /api/v1/venues", venuesHandler.ListPublic)
	mux.HandleFunc("GET /api/v1/venues/{id}", venuesHandler.Get)
	mux.HandleFunc("GET /api/v1/venues/{id}/seatmap", venuesHandler.SeatMap)
	mux.HandleFunc("GET /api/v1/events", eventsHandler.ListPublic)
	mux.HandleFunc("GET /api/v1/events/{id}", eventsHandler.Get)
	mux.HandleFunc("GET /api/v1/schedules/{id}/seatmap", eventsHandler.ScheduleSeatmap)
	mux.HandleFunc("GET /api/v1/seats/{seatId}/view", seatIntelHandler.SeatView)
	mux.HandleFunc("GET /api/v1/schedules/{id}/recommendations", recsHandler.Recommend)
	mux.HandleFunc("POST /api/v1/schedules/{id}/compare", recsHandler.Compare)

	// Admin (deny-by-default: RequireAuth + RequirePermission on every route).
	mux.Handle("GET /api/v1/admin/stats",
		protect(guard, "admin:read", adminHandler.Stats))
	mux.Handle("GET /api/v1/admin/users",
		protect(guard, "user:manage", adminHandler.Users))
	mux.Handle("GET /api/v1/admin/audit-logs",
		protect(guard, "audit:read", adminHandler.AuditLogs))

	// Admin — venue & geometry management.
	mux.Handle("GET /api/v1/admin/venues",
		protect(guard, "admin:read", venuesHandler.ListAdmin))
	mux.Handle("POST /api/v1/admin/venues",
		protect(guard, "venue:create", venuesHandler.Create))
	mux.Handle("POST /api/v1/admin/venues/{id}/publish",
		protect(guard, "venue:update", venuesHandler.Publish))
	mux.Handle("PATCH /api/v1/admin/venues/{id}/calibration",
		protect(guard, "venue:calibrate", venuesHandler.Calibrate))
	mux.Handle("POST /api/v1/admin/venues/{id}/sections",
		protect(guard, "venue:geometry:write", venuesHandler.CreateSection))
	mux.Handle("POST /api/v1/admin/sections/{id}/seats",
		protect(guard, "venue:geometry:write", venuesHandler.CreateSeats))
	mux.Handle("POST /api/v1/admin/venues/{id}/targets",
		protect(guard, "venue:geometry:write", venuesHandler.CreateTarget))
	mux.Handle("POST /api/v1/admin/venues/{id}/obstacles",
		protect(guard, "venue:geometry:write", venuesHandler.CreateObstacle))

	// Admin — events, schedules, inventory.
	mux.Handle("POST /api/v1/admin/events",
		protect(guard, "event:create", eventsHandler.Create))
	mux.Handle("POST /api/v1/admin/events/{id}/publish",
		protect(guard, "event:update", eventsHandler.Publish))
	mux.Handle("POST /api/v1/admin/events/{id}/schedules",
		protect(guard, "event:create", eventsHandler.CreateSchedule))
	mux.Handle("POST /api/v1/admin/schedules/{id}/inventory",
		protect(guard, "inventory:write", eventsHandler.GenerateInventory))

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
		MaxHeaderBytes:    1 << 20,
	}

	// Background sweeper: release expired holds and stale pending bookings.
	sweepStop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-sweepStop:
				return
			case <-ticker.C:
				holds, bks, err := bookingsSvc.Sweep(context.Background())
				if err != nil {
					logger.Error("hold sweep failed", "error", err)
				} else if holds > 0 || bks > 0 {
					logger.Info("hold sweep", "expired_holds", holds, "expired_bookings", bks)
				}
			}
		}
	}()
	defer close(sweepStop)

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

// protect chains RequireAuth -> RequirePermission -> handler for an admin route.
func protect(guard *authz.Middleware, permission string, h http.HandlerFunc) http.Handler {
	return guard.RequireAuth(guard.RequirePermission(permission)(h))
}
