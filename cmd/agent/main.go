package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/ali-practicum/metron/internal/agent"
	"github.com/ali-practicum/metron/internal/agent/publisher"
)

func main() {
	parseFlags()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("failed to run agent", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	baseURL := "http://" + addr.String()
	httpPublisher := publisher.NewHTTPPublisher(baseURL)
	a, err := agent.New(time.Duration(pollInterval)*time.Second, time.Duration(reportInterval)*time.Second, logger, httpPublisher)

	if err != nil {
		return err
	}
	a.Run()
	return nil
}
