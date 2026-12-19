package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-service-template/internal/app"
	"go-service-template/internal/config"
	"go-service-template/internal/logging"
	"go-service-template/pkg/crypto"
)

var buildSHA = "local"

func main() {
	logger := setupLogger()

	cfg, err := config.New()
	if err != nil {
		logger.Error("failed to read config", "component", "app", "error_kind", logging.ErrorKind(err))
		os.Exit(1)
	}

	if cfg.Mode == "worker" {
		crypto.UseWorkerBudget()
	}

	logger = logger.With("mode", cfg.Mode)
	a, err := app.New(context.Background(), cfg, logger)
	if err != nil {
		logger.Error("failed to create app", "component", "app", "error_kind", logging.ErrorKind(err))
		os.Exit(1)
	}

	if cfg.Mode == "migrate" {
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errChan := make(chan error, 1)
	a.Start(errChan)

	select {
	case err := <-errChan:
		logger.Error("service failed", "component", "app", "error_kind", logging.ErrorKind(err))
		os.Exit(1)
	case <-ctx.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := a.Stop(ctx); err != nil {
			logger.Error("failed to stop server", "component", "app", "error_kind", logging.ErrorKind(err))
			os.Exit(1)
		}
	}
}

func setupLogger() *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	})

	logger := slog.New(handler).With("backend_version", buildSHA[:min(12, len(buildSHA))])
	slog.SetDefault(logger)
	return logger
}
