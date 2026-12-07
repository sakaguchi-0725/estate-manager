package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port         string
	DatabaseURL  string
	ImageBaseURL string
}

func Load() Config {
	return Config{
		Port:         envOrDefault("PORT", "8080"),
		DatabaseURL:  mustEnv("DATABASE_URL"),
		ImageBaseURL: mustEnv("IMAGE_BASE_URL"),
	}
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
