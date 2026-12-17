package config

import (
	"fmt"
	"log/slog"
	"os"
	"time"
)

type Env string

const (
	Dev  Env = "dev"
	Stg  Env = "stg"
	Prod Env = "prod"
)

type Config struct {
	Env           Env
	Port          string
	DatabaseURL   string
	ImageBaseURL  string
	SessionMaxAge time.Duration
	AWS           AWS
}

type AWS struct {
	Region     string
	UserPool   Cognito
	AgencyPool Cognito
	AdminPool  Cognito
	SES        SES
	S3         S3
}

type Cognito struct {
	UserPoolID string
	ClientID   string
}

type SES struct {
	From string
}

type S3 struct {
	Bucket        string
	UploadBaseURL string
	KeyPairID     string
	PrivateKey    string
}

func Load() Config {
	return Config{
		Env:           mustAppEnv(),
		Port:          envOrDefault("PORT", "8080"),
		DatabaseURL:   mustEnv("DATABASE_URL"),
		ImageBaseURL:  mustEnv("IMAGE_BASE_URL"),
		SessionMaxAge: mustDuration("SESSION_MAX_AGE", "720h"),
		AWS: AWS{
			Region:     mustEnv("AWS_REGION"),
			UserPool:   mustCognito("USER"),
			AgencyPool: mustCognito("AGENCY"),
			AdminPool:  mustCognito("ADMIN"),
			SES:        SES{From: mustEnv("MAIL_FROM")},
			S3: S3{
				Bucket:        mustEnv("S3_BUCKET"),
				UploadBaseURL: mustEnv("UPLOAD_BASE_URL"),
				KeyPairID:     mustEnv("CLOUDFRONT_KEY_PAIR_ID"),
				PrivateKey:    mustEnv("CLOUDFRONT_PRIVATE_KEY"),
			},
		},
	}
}

func (c *Config) LogLevel() slog.Level {
	if c.Env == Dev {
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
	case Dev, Stg, Prod:
		return e
	default:
		panic(fmt.Sprintf("config: APP_ENV must be dev, stg or prod: %q", e))
	}
}

func mustCognito(prefix string) Cognito {
	return Cognito{
		UserPoolID: mustEnv("COGNITO_" + prefix + "_USER_POOL_ID"),
		ClientID:   mustEnv("COGNITO_" + prefix + "_CLIENT_ID"),
	}
}

func mustDuration(key, def string) time.Duration {
	v := envOrDefault(key, def)
	d, err := time.ParseDuration(v)
	if err != nil {
		panic(fmt.Sprintf("config: %s must be a duration: %q", key, v))
	}
	return d
}
