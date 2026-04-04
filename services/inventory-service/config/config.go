package config

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	AppEnv             string        `mapstructure:"APP_ENV"`
	LogLevel           string        `mapstructure:"LOG_LEVEL"`
	HTTPPort           int           `mapstructure:"HTTP_PORT"`
	DatabaseURL        string        `mapstructure:"DATABASE_URL"`
	RedisURL           string        `mapstructure:"REDIS_URL"`
	KafkaBrokers       string        `mapstructure:"KAFKA_BROKERS"`
	JWTSecret          string        `mapstructure:"JWT_SECRET"`
	ReservationTTL     time.Duration `mapstructure:"RESERVATION_TTL"`
	LowStockThreshold  int           `mapstructure:"LOW_STOCK_THRESHOLD"`
	ShutdownTimeout    time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`
}

func Load() *Config {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("no .env file: %v", err)
	}
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("config unmarshal: %v", err)
	}
	if cfg.HTTPPort == 0 {
		cfg.HTTPPort = 8005
	}
	if cfg.ReservationTTL == 0 {
		cfg.ReservationTTL = 30 * time.Minute
	}
	if cfg.LowStockThreshold == 0 {
		cfg.LowStockThreshold = 10
	}
	if cfg.ShutdownTimeout == 0 {
		cfg.ShutdownTimeout = 15 * time.Second
	}
	return &cfg
}