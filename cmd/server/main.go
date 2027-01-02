package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ali-practicum/metron/internal/server"
	"github.com/ali-practicum/metron/internal/server/config"
	"github.com/ali-practicum/metron/internal/server/service"
	"github.com/ali-practicum/metron/internal/server/storage"
)

func main() {
	cfg, err := config.ParseFlags(os.Args[1:])

	if errors.Is(err, flag.ErrHelp) {
		return
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err != nil {
		logger.Error("failed to parse config", "error", err)
		os.Exit(1)
	}

	if err := run(cfg, logger); err != nil {
		logger.Error("failed to run server", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, logger *slog.Logger) error {
	const (
		readHeaderTimeout = 5 * time.Second
		shutdownTimeout   = 30 * time.Second
	)

	storage := storage.NewMemoryStorage()
	c, err := service.NewCollector(storage)

	if err != nil {
		return err
	}
	r := server.NewRouter(c, logger)

	srv := &http.Server{
		Addr:              cfg.Addr.String(),
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 1)

	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}

	logger.Info("HTTP server listening", "address", listener.Addr().String())

	go func() {
		serverErr <- srv.Serve(listener)
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		stop()
		logger.Info("shutdown signal received")
	}
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		shutdownTimeout,
	)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
