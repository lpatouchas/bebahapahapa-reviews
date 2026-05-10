// Package main runs the Bebahapahapa Reviews HTTP API.
//
// @title           Bebahapahapa Reviews API
// @version         1.0
// @description     Private review platform API (auth, reviews, users).
// @BasePath        /
// @schemes         http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lpatouchas/bebahapahapa-reviews/docs"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/config"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra"
	apihttp "github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http"
	applogger "github.com/lpatouchas/bebahapahapa-reviews/internal/pkg/logger"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := applogger.Init(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(log)

	if err := infra.RunMigrations(cfg.MigrationsPath, cfg.DatabaseURL); err != nil {
		return err
	}

	rootCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	svcs, err := infra.NewServices(rootCtx, cfg)
	if err != nil {
		return err
	}
	defer svcs.Pool.Close()

	infra.StartBackgroundJobs(rootCtx, svcs.Pool, svcs.Prom)

	handler := apihttp.NewRouter(cfg, svcs.App, svcs.Pool, svcs.Prom)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-rootCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		slog.Info("shutdown complete")
		return nil
	case err := <-errCh:
		return err
	}
}
