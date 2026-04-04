package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/fashion-platform/shared/logger"
	"github.com/fashion-platform/api-gateway/config"
	"github.com/fashion-platform/api-gateway/internal/handler"
	"github.com/fashion-platform/api-gateway/internal/middleware"
	"github.com/fashion-platform/api-gateway/internal/proxy"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, "api-gateway")
	defer log.Sync()

	// ── Proxies ────────────────────────────────────────────────────────────
	tenantProxy  := proxy.New(cfg.TenantServiceURL, log)
	authProxy    := proxy.New(cfg.AuthServiceURL, log)
	userProxy    := proxy.New(cfg.UserServiceURL, log)
	productProxy := proxy.New(cfg.ProductServiceURL, log)

	// ── Rate limiter ───────────────────────────────────────────────────────
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimitPerMin)

	// ── Router ────────────────────────────────────────────────────────────
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())
	r.Use(middleware.Logger(log))
	r.Use(rateLimiter.Middleware())

	// ── Health ────────────────────────────────────────────────────────────
	upstreams := map[string]string{
		"tenant-service":  cfg.TenantServiceURL,
		"auth-service":    cfg.AuthServiceURL,
		"user-service":    cfg.UserServiceURL,
		"product-service": cfg.ProductServiceURL,
	}
	r.GET("/health", handler.HealthHandler(upstreams))
	r.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// ── Public routes (no JWT required) ───────────────────────────────────
	// Auth
	r.Any("/api/v1/auth/*path", authProxy.Handler())

	// Tenant resolution
	r.GET("/resolve", tenantProxy.Handler())

	// Public product reads
	r.GET("/api/v1/products",          productProxy.Handler())
	r.GET("/api/v1/products/:id",      productProxy.Handler())
	r.GET("/api/v1/products/:id/variants", productProxy.Handler())
	r.GET("/api/v1/categories",        productProxy.Handler())

	// ── Protected routes (JWT required) ───────────────────────────────────
	jwtAuth := middleware.JWTAuth(cfg.JWTSecret)

	protected := r.Group("/", jwtAuth)
	{
		// Tenants (admin only in prod — for now open with JWT)
		protected.Any("/api/v1/tenants",     tenantProxy.Handler())
		protected.Any("/api/v1/tenants/:id", tenantProxy.Handler())

		// Users
		protected.Any("/api/v1/users/*path", userProxy.Handler())

		// Product writes
		protected.POST("/api/v1/products",                productProxy.Handler())
		protected.PUT("/api/v1/products/:id",             productProxy.Handler())
		protected.DELETE("/api/v1/products/:id",          productProxy.Handler())
		protected.POST("/api/v1/products/:id/variants",   productProxy.Handler())
		protected.POST("/api/v1/categories",              productProxy.Handler())
	}

	// ── Server ────────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	go func() {
		log.Info("api_gateway_start", zap.Int("port", cfg.HTTPPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("gateway_error", zap.Error(err))
		}
	}()

	<-ctx.Done()
	log.Info("shutdown_initiated")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	srv.Shutdown(shutdownCtx)
	log.Info("shutdown_complete")
}