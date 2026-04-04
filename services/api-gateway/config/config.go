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
	JWTSecret          string        `mapstructure:"JWT_SECRET"`
	RateLimitPerMin    int           `mapstructure:"RATE_LIMIT_PER_MIN"`
	TenantServiceURL   string        `mapstructure:"TENANT_SERVICE_URL"`
	AuthServiceURL     string        `mapstructure:"AUTH_SERVICE_URL"`
	UserServiceURL     string        `mapstructure:"USER_SERVICE_URL"`
	ProductServiceURL  string        `mapstructure:"PRODUCT_SERVICE_URL"`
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
		log.Fatalf("config unmarshal failed: %v", err)
	}
	if cfg.HTTPPort == 0 {
		cfg.HTTPPort = 8000
	}
	if cfg.RateLimitPerMin == 0 {
		cfg.RateLimitPerMin = 100
	}
	if cfg.ShutdownTimeout == 0 {
		cfg.ShutdownTimeout = 15 * time.Second
	}
	return &cfg
}