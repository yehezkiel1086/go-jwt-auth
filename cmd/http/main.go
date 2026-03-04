package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/yehezkiel1086/go-jwt-auth/internal/adapter/config"
	"github.com/yehezkiel1086/go-jwt-auth/internal/adapter/handler"
	"github.com/yehezkiel1086/go-jwt-auth/internal/adapter/storage/postgres"
	"github.com/yehezkiel1086/go-jwt-auth/internal/adapter/storage/postgres/repository"
	"github.com/yehezkiel1086/go-jwt-auth/internal/core/domain"
	"github.com/yehezkiel1086/go-jwt-auth/internal/core/service"
)

func handleError(msg string, err error) {
	if err != nil {
		slog.Error(msg, "error", err)
		os.Exit(1)
	}
}

func main() {
	// load .env configs
	conf, err := config.New()
	handleError("failed to load .env configs", err)
	slog.Info(".env configs loaded successfully", "app", conf.App.Name, "env", conf.App.Env)

	ctx := context.Background()

	// init db
	db, err := postgres.New(ctx, conf.DB)
	handleError("failed to init db", err)
	slog.Info("db initialized successfully")

	// migrate dbs
	err = db.Migrate(&domain.User{})
	handleError("failed to migrate db", err)
	slog.Info("db migrated successfully")

	// init redis

	// dependency injections
	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)

	authSvc := service.NewAuthService(conf.JWT, userRepo)
	authHandler := handler.NewAuthHandler(conf.App, conf.JWT, authSvc)

	// init router
	r, err := handler.NewRouter(
		conf.JWT,
		userHandler,
		authHandler,
	)
	handleError("failed to init router", err)
	slog.Info("router initialized successfully")

	// run server
	err = r.Run(conf.HTTP)
	handleError("failed to run server", err)
	slog.Info("server running successfully", "host", conf.HTTP.Host, "port", conf.HTTP.Port)
}
