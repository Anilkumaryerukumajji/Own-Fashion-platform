package config

import (
	"log"
	"os"
	"time"
	"github.com/spf13/viper"
)

type Config struct {
	AppEnv          string        `mapstructure:"APP_ENV"`
	LogLevel        string        `mapstructure:"LOG_LEVEL"`
	HTTPPort        int           `mapstructure:"HTTP_PORT"`
	DatabaseURL     string        `mapstructure:"DATABASE_URL"`
	JWTSecret       string        `mapstructure:"JWT_SECRET"`
	ShutdownTimeout time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`
}

func Load() *Config {
	viper.AutomaticEnv()
	viper.BindEnv("APP_ENV")
	viper.BindEnv("LOG_LEVEL")
	viper.BindEnv("HTTP_PORT")
	viper.BindEnv("DATABASE_URL")
	viper.BindEnv("JWT_SECRET")
	viper.BindEnv("SHUTDOWN_TIMEOUT")
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("no .env file: %v", err)
	}
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("config unmarshal failed: %v", err)
	}
	if cfg.DatabaseURL == "" { cfg.DatabaseURL = os.Getenv("DATABASE_URL") }
	if cfg.JWTSecret    == "" { cfg.JWTSecret    = os.Getenv("JWT_SECRET") }
	if cfg.HTTPPort      == 0  { cfg.HTTPPort      = 8020 }
	if cfg.ShutdownTimeout == 0 { cfg.ShutdownTimeout = 15 * time.Second }
	return &cfg
}
