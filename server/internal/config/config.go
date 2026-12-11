package config

import (
	"fmt"
	"log/slog"
	"os"
)

type Env string

const (
	EnvDev  Env = "dev"
	EnvStg  Env = "stg"
	EnvProd Env = "prod"
)

type Config struct {
	Env          Env
	Port         string
	DatabaseURL  string
	ImageBaseURL string
}

func Load() Config {
	return Config{
		Env:          mustAppEnv(),
		Port:         envOrDefault("PORT", "8080"),
		DatabaseURL:  mustEnv("DATABASE_URL"),
		ImageBaseURL: mustEnv("IMAGE_BASE_URL"),
	}
}

func (c Config) LogLevel() slog.Level {
	if c.Env == EnvDev {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("config: %s is required", key))
	}
	return v
}

func mustAppEnv() Env {
	switch e := Env(mustEnv("APP_ENV")); e {
	case EnvDev, EnvStg, EnvProd:
		return e
	default:
		panic(fmt.Sprintf("config: APP_ENV must be dev, stg or prod: %q", e))
	}
}
