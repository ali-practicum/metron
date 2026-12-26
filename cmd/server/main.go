package main

import (
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"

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
	storage := storage.NewMemoryStorage()
	c, err := service.NewCollector(storage)
	if err != nil {
		return err
	}
	r := server.NewRouter(c, logger)
	return http.ListenAndServe(cfg.Addr.String(), r)
}
