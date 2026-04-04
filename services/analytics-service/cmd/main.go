package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/aurixya/fashion-platform/services/analytics-service/config"
	handler "github.com/aurixya/fashion-platform/services/analytics-service/internal/handler/http"
	"github.com/aurixya/fashion-platform/shared/logger"
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.AppEnv, cfg.LogLevel)

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{cfg.ClickHouseAddr},
		Auth: clickhouse.Auth{Database: cfg.ClickHouseDB},
	})
	if err != nil {
		log.Fatal("clickhouse_connect_failed", zap.Error(err))
	}
	if err := conn.Ping(context.Background()); err != nil {
		log.Fatal("clickhouse_ping_failed", zap.Error(err))
	}
	log.Info("clickhouse_connected", zap.String("service", "analytics-service"), zap.String("env", cfg.AppEnv))

	h := handler.NewAnalyticsHandler(log)

	if cfg.AppEnv == "production" { gin.SetMode(gin.ReleaseMode) }
	r := gin.New()
	r.Use(gin.Recovery())
	h.RegisterRoutes(r)

	srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.HTTPPort), Handler: r}
	log.Info("http_server_start", zap.String("service", "analytics-service"), zap.String("env", cfg.AppEnv), zap.Int("port", cfg.HTTPPort))

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server_failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	srv.Shutdown(ctx)
}
