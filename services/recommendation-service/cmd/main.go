package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/fashion-platform/recommendation-service/config"
	handler "github.com/fashion-platform/recommendation-service/internal/handler/http"
	"github.com/fashion-platform/recommendation-service/internal/repository"
	"github.com/fashion-platform/recommendation-service/internal/service"
	"github.com/fashion-platform/shared/logger"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, "recommendation-service")
	defer log.Sync()

	// MongoDB
	mongoClient, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatal("mongo_connect_failed", zap.Error(err))
	}
	if err := mongoClient.Ping(context.Background(), nil); err != nil {
		log.Fatal("mongo_ping_failed", zap.Error(err))
	}
	db := mongoClient.Database(cfg.MongoDB)
	log.Info("mongo_connected", zap.String("db", cfg.MongoDB))

	// Redis
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		log.Fatal("redis_connect_failed", zap.Error(err))
	}
	log.Info("redis_connected")

	repo := repository.NewRecommendationRepository(db, log)
	svc  := service.NewRecommendationService(repo, rdb, log)
	h    := handler.NewRecommendationHandler(svc, log, cfg.JWTSecret)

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
	rdb.Close()
	log.Info("shutdown_complete")
}
