package config

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	AppEnv           string        `mapstructure:"APP_ENV"`
	LogLevel         string        `mapstructure:"LOG_LEVEL"`
	HTTPPort         int           `mapstructure:"HTTP_PORT"`
	DatabaseURL      string        `mapstructure:"DATABASE_URL"`
	KafkaBrokers     string        `mapstructure:"KAFKA_BROKERS"`
	ElasticsearchURL string        `mapstructure:"ELASTICSEARCH_URL"`
	JWTSecret        string        `mapstructure:"JWT_SECRET"`
	ShutdownTimeout  time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`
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
		cfg.HTTPPort = 8004
	}
	if cfg.ShutdownTimeout == 0 {
		cfg.ShutdownTimeout = 15 * time.Second
	}
	if cfg.ElasticsearchURL == "" {
		cfg.ElasticsearchURL = "http://localhost:9200"
	}
	return &cfg
}