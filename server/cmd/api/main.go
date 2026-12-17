package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/sakaguchi-0725/estate-manager/server/internal/auth"
	"github.com/sakaguchi-0725/estate-manager/server/internal/aws"
	"github.com/sakaguchi-0725/estate-manager/server/internal/config"
	"github.com/sakaguchi-0725/estate-manager/server/internal/favorite"
	"github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/inquiry"
	"github.com/sakaguchi-0725/estate-manager/server/internal/line"
	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
	"github.com/sakaguchi-0725/estate-manager/server/internal/property"
	"github.com/sakaguchi-0725/estate-manager/server/internal/store"
	"github.com/sakaguchi-0725/estate-manager/server/internal/storeapplication"
	"github.com/sakaguchi-0725/estate-manager/server/internal/user"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel()})))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	db, err := postgres.NewDB(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	userAuth, err := aws.NewCognito(ctx, cfg.AWS.Region, cfg.AWS.UserPool)
	if err != nil {
		return err
	}
	agencyAuth, err := aws.NewCognito(ctx, cfg.AWS.Region, cfg.AWS.AgencyPool)
	if err != nil {
		return err
	}
	adminAuth, err := aws.NewCognito(ctx, cfg.AWS.Region, cfg.AWS.AdminPool)
	if err != nil {
		return err
	}

	mail, err := aws.NewSES(ctx, cfg.AWS.Region, cfg.AWS.SES)
	if err != nil {
		return err
	}
	storage, err := aws.NewS3(ctx, cfg.AWS.Region, &cfg.AWS.S3)
	if err != nil {
		return err
	}

	srv, err := http.NewServer(http.Config{
		Port:   cfg.Port,
		Cookie: http.CookieConfig{MaxAge: cfg.SessionMaxAge},
	})
	if err != nil {
		return err
	}
	srv.Routes(&http.Handlers{
		PropertyHandler: http.NewPropertyHandler(property.New(db, storage, cfg.ImageBaseURL)),
		LineHandler:     http.NewLineHandler(line.New(db)),
		FavoriteHandler: http.NewFavoriteHandler(favorite.New(db, cfg.ImageBaseURL)),
		InquiryHandler:  http.NewInquiryHandler(inquiry.New(db, mail)),
		UserHandler:     http.NewUserHandler(user.New(db, userAuth)),
		AuthHandler: http.NewAuthHandler(auth.New(db, auth.Providers{
			User:  userAuth,
			Staff: agencyAuth,
			Admin: adminAuth,
		})),
		StoreApplicationHandler: http.NewStoreApplicationHandler(
			storeapplication.New(db, agencyAuth, mail),
		),
		StoreHandler: http.NewStoreHandler(store.New(db, agencyAuth)),
	})

	return srv.Run(ctx)
}
