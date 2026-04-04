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
	ClickHouseAddr  string        `mapstructure:"CLICKHOUSE_ADDR"`
	ClickHouseDB    string        `mapstructure:"CLICKHOUSE_DB"`
	JWTSecret       string        `mapstructure:"JWT_SECRET"`
	ShutdownTimeout time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`
}

func Load() *Config {
	viper.AutomaticEnv()
	viper.BindEnv("APP_ENV")
	viper.BindEnv("LOG_LEVEL")
	viper.BindEnv("HTTP_PORT")
	viper.BindEnv("CLICKHOUSE_ADDR")
	viper.BindEnv("CLICKHOUSE_DB")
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
	if cfg.ClickHouseAddr == "" { cfg.ClickHouseAddr = os.Getenv("CLICKHOUSE_ADDR") }
	if cfg.JWTSecret      == "" { cfg.JWTSecret      = os.Getenv("JWT_SECRET") }
	if cfg.HTTPPort        == 0  { cfg.HTTPPort        = 8018 }
	if cfg.ClickHouseAddr == "" { cfg.ClickHouseAddr  = "localhost:9000" }
	if cfg.ClickHouseDB   == "" { cfg.ClickHouseDB    = "analytics" }
	if cfg.ShutdownTimeout == 0 { cfg.ShutdownTimeout = 15 * time.Second }
	return &cfg
}
