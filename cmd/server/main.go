package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/ali-practicum/metron/internal/server"
	"github.com/ali-practicum/metron/internal/server/service"
	"github.com/ali-practicum/metron/internal/server/storage"
)

func main() {
	parseFlags()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(); err != nil {
		logger.Error("failed to run server", "error", err)
		os.Exit(1)
	}
}

func run() error {
	storage := storage.NewMemoryStorage()
	c, err := service.NewCollector(storage)
	if err != nil {
		return err
	}
	r := server.NewRouter(c)
	return http.ListenAndServe(addr.String(), r)
}
