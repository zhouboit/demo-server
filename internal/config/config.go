package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App       AppConfig
	HTTP      HTTPConfig
	GRPC      GRPCConfig
	Database  DatabaseConfig
	Log       LogConfig
	Heartbeat HeartbeatConfig
}

type AppConfig struct {
	Name    string
	Version string
}

type HTTPConfig struct {
	Port int
}

type GRPCConfig struct {
	Port int
}

type DatabaseConfig struct {
	Type     string
	Path     string
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

type LogConfig struct {
	Level  string
	Format string
}

type HeartbeatConfig struct {
	Interval time.Duration
	Timeout  time.Duration
}

func Load() (*Config, error) {
	v := viper.New()

	v.SetConfigName("application")
	v.SetConfigType("properties")
	v.AddConfigPath("./resources")
	v.AddConfigPath("../resources")

	// Defaults
	v.SetDefault("app.name", "dome-server")
	v.SetDefault("app.version", "1.0.0")
	v.SetDefault("http.port", 8080)
	v.SetDefault("grpc.port", 50051)
	v.SetDefault("db.type", "sqlite")
	v.SetDefault("db.path", "./data/app.db")
	v.SetDefault("db.host", "localhost")
	v.SetDefault("db.port", 3306)
	v.SetDefault("db.user", "root")
	v.SetDefault("db.password", "password")
	v.SetDefault("db.name", "demo_db")
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")
	v.SetDefault("heartbeat.interval", "30s")
	v.SetDefault("heartbeat.timeout", "5m")

	// Environment variable override with DOME_ prefix
	v.SetEnvPrefix("DOME")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	cfg := &Config{}

	cfg.App.Name = v.GetString("app.name")
	cfg.App.Version = v.GetString("app.version")
	cfg.HTTP.Port = v.GetInt("http.port")
	cfg.GRPC.Port = v.GetInt("grpc.port")

	cfg.Database.Type = v.GetString("db.type")
	cfg.Database.Path = v.GetString("db.path")
	cfg.Database.Host = v.GetString("db.host")
	cfg.Database.Port = v.GetInt("db.port")
	cfg.Database.User = v.GetString("db.user")
	cfg.Database.Password = v.GetString("db.password")
	cfg.Database.Name = v.GetString("db.name")

	cfg.Log.Level = v.GetString("log.level")
	cfg.Log.Format = v.GetString("log.format")

	intervalStr := v.GetString("heartbeat.interval")
	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		interval = 30 * time.Second
	}
	cfg.Heartbeat.Interval = interval

	timeoutStr := v.GetString("heartbeat.timeout")
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		timeout = 5 * time.Minute
	}
	cfg.Heartbeat.Timeout = timeout

	return cfg, nil
}
