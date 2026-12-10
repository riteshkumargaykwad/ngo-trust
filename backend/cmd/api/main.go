package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/trust-ngo/backend/internal/app"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/database"
	"github.com/trust-ngo/backend/internal/jobs"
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

	// Wiring lives in internal/app: repository -> service -> controller -> routes.
	application, err := app.New(cfg, db, log)
	if err != nil {
		log.Error("application setup failed", "error", err)
		os.Exit(1)
	}

	if cfg.SeedAdminEmail != "" {
		created, err := application.Auth.EnsureAdmin(context.Background(), cfg.SeedAdminName, cfg.SeedAdminEmail, cfg.SeedAdminPassword)
		if err != nil {
			log.Error("seeding the platform admin failed", "error", err)
			os.Exit(1)
		}
		log.Info("platform admin ready", "email", cfg.SeedAdminEmail, "created", created)
	}

	// Background workers stop when the process is asked to shut down.
	workers, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	if application.Emails != nil {
		go jobs.Every(workers, "email-worker", cfg.EmailInterval, log, jobs.EmailWorkerRun(application.Emails, log))
		log.Info("email worker started", "smtp_host", cfg.SMTPHost, "interval", cfg.EmailInterval.String())
	} else {
		log.Warn("SMTP_HOST is not set: emails stay queued in email_outbox and are not sent")
	}
	go jobs.Every(workers, "recurring-donations", cfg.RecurringInterval, log, jobs.RecurringRun(application.Subscriptions, log))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      application.Router,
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
	stopWorkers()

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
}
