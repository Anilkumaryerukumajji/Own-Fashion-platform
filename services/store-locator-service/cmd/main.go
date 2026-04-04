package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/aurixya/fashion-platform/services/store-locator-service/config"
	handler "github.com/aurixya/fashion-platform/services/store-locator-service/internal/handler/http"
	"github.com/aurixya/fashion-platform/services/store-locator-service/internal/model"
	"github.com/aurixya/fashion-platform/services/store-locator-service/internal/repository"
	"github.com/aurixya/fashion-platform/services/store-locator-service/internal/service"
	"github.com/aurixya/fashion-platform/shared/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.AppEnv, cfg.LogLevel)

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("db_connect_failed", zap.Error(err))
	}
	log.Info("db_connected", zap.String("service", "store-locator-service"), zap.String("env", cfg.AppEnv))

	db.AutoMigrate(&model.Store{})

	repo := repository.NewStoreRepository(db)
	svc  := service.NewStoreService(repo, log)
	h    := handler.NewStoreHandler(svc, log)

	if cfg.AppEnv == "production" { gin.SetMode(gin.ReleaseMode) }
	r := gin.New()
	r.Use(gin.Recovery())
	h.RegisterRoutes(r)

	srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.HTTPPort), Handler: r}
	log.Info("http_server_start", zap.String("service", "store-locator-service"), zap.String("env", cfg.AppEnv), zap.Int("port", cfg.HTTPPort))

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
