package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RakhimovAns/task/internal/config"
	"github.com/RakhimovAns/task/internal/logging"
	"github.com/RakhimovAns/task/internal/repository"
	"github.com/RakhimovAns/task/internal/service"
	httptransport "github.com/RakhimovAns/task/internal/transport/http"
	"golang.org/x/sync/errgroup"
)

type App struct {
	server *http.Server
	logger *logging.AsyncLogger
}

func New() *App {
	logger := logging.NewAsyncLogger(256)
	go logger.Run()

	repo := repository.NewInMemoryTaskRepo()
	svc := service.NewTaskService(repo, logger)

	handler := httptransport.NewHandler(svc, logger)
	port := config.RestPort()
	addr := fmt.Sprintf(":%d", port)

	server := &http.Server{
		Addr:              addr,
		Handler:           handler.Router(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return &App{server: server, logger: logger}
}

func (a *App) Run(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		slog.Info("start server", "addr", a.server.Addr)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		return nil
	})

	eg.Go(func() error {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case sig := <-sigCh:
			slog.Info("signal received, shutting down...", "signal", sig)
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return a.Shutdown(shutdownCtx)
		}
	})

	return eg.Wait()
}

func (a *App) Shutdown(ctx context.Context) error {
	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}
	a.logger.Close()

	return nil
}
