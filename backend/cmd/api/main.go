package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/controllers"
	"github.com/trust-ngo/backend/internal/database"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/routes"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/migrations"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		log.Error("configuration error", "error", err)
		os.Exit(1)
	}

	if cfg.AutoMigrate {
		log.Info("applying database migrations")
		if err := database.RunMigrations(cfg.DatabaseURL, migrations.FS); err != nil {
			log.Error("migration failed", "error", err)
			os.Exit(1)
		}
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer func() { _ = database.Close(db) }()

	// Wiring: repository -> service -> controller (see docs/design/mvc-architecture.md).
	categoryRepo := repositories.NewCategoryRepository(db)
	categorySvc := services.NewCategoryService(categoryRepo)

	router := routes.New(routes.Dependencies{
		Config:   cfg,
		Logger:   log,
		Health:   controllers.NewHealthController(database.Pinger{DB: db}, cfg.Version),
		Category: controllers.NewCategoryController(categorySvc),
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	go func() {
		log.Info("api listening", "port", cfg.Port, "env", cfg.Env, "version", cfg.Version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Info("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
}
