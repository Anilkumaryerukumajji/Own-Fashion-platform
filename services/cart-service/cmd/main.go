package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/fashion-platform/cart-service/config"
	"github.com/fashion-platform/cart-service/internal/event"
	handler "github.com/fashion-platform/cart-service/internal/handler/http"
	"github.com/fashion-platform/cart-service/internal/repository"
	"github.com/fashion-platform/cart-service/internal/service"
	"github.com/fashion-platform/shared/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, "cart-service")
	defer log.Sync()

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("db_connect_failed", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	log.Info("db_connected")

	producer := event.NewProducer(cfg.KafkaBrokers, log)
	defer producer.Close()

	repo := repository.NewCartRepository(db)
	svc  := service.NewCartService(repo, producer, log, cfg.CartTTL)
	h    := handler.NewCartHandler(svc, log, cfg.JWTSecret)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())
	h.RegisterRoutes(router)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	go func() {
		log.Info("http_server_start", zap.Int("port", cfg.HTTPPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("http_server_error", zap.Error(err))
		}
	}()

	<-ctx.Done()
	log.Info("shutdown_initiated")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	srv.Shutdown(shutdownCtx)
	sqlDB.Close()
	log.Info("shutdown_complete")
}
