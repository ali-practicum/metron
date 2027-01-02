package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ali-practicum/metron/internal/agent"
	"github.com/ali-practicum/metron/internal/agent/config"
	"github.com/ali-practicum/metron/internal/agent/publisher"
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
		logger.Error("failed to run agent", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, logger *slog.Logger) error {
	baseURL := "http://" + cfg.Addr.String()
	httpPublisher := publisher.NewHTTPPublisher(baseURL)
	a, err := agent.New(time.Duration(cfg.PollInterval)*time.Second, time.Duration(cfg.ReportInterval)*time.Second, logger, httpPublisher)

	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	logger.Info(
		"agent started",
		"server_url", baseURL,
		"poll_interval", cfg.PollInterval,
		"report_interval", cfg.ReportInterval,
	)

	a.Run(ctx)
	return nil
}
