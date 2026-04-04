package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/fashion-platform/search-service/config"
	handler "github.com/fashion-platform/search-service/internal/handler/http"
	"github.com/fashion-platform/search-service/internal/repository"
	"github.com/fashion-platform/search-service/internal/service"
	"github.com/fashion-platform/shared/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, "search-service")
	defer log.Sync()

	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{cfg.ElasticsearchURL},
	})
	if err != nil {
		log.Fatal("es_connect_failed", zap.Error(err))
	}
	res, err := es.Info()
	if err != nil {
		log.Fatal("es_ping_failed", zap.Error(err))
	}
	res.Body.Close()
	log.Info("es_connected", zap.String("url", cfg.ElasticsearchURL))

	repo := repository.NewSearchRepository(es, log)
	svc  := service.NewSearchService(repo, log)
	h    := handler.NewSearchHandler(svc, log, cfg.JWTSecret)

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
	log.Info("shutdown_complete")
}
