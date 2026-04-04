package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/fashion-platform/cms-service/config"
	handler "github.com/fashion-platform/cms-service/internal/handler/http"
	"github.com/fashion-platform/cms-service/internal/repository"
	"github.com/fashion-platform/cms-service/internal/service"
	"github.com/fashion-platform/shared/logger"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, "cms-service")
	defer log.Sync()

	mongoClient, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatal("mongo_connect_failed", zap.Error(err))
	}
	if err := mongoClient.Ping(context.Background(), nil); err != nil {
		log.Fatal("mongo_ping_failed", zap.Error(err))
	}
	db := mongoClient.Database(cfg.MongoDB)
	log.Info("mongo_connected", zap.String("db", cfg.MongoDB))

	repo := repository.NewCMSRepository(db, log)
	svc  := service.NewCMSService(repo, log)
	h    := handler.NewCMSHandler(svc, log, cfg.JWTSecret)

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
	mongoClient.Disconnect(shutdownCtx)
	log.Info("shutdown_complete")
}
