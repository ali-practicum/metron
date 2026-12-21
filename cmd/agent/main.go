package main

import (
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/ali-practicum/metron/internal/agent"
	"github.com/ali-practicum/metron/internal/agent/publisher"
)

func main() {
	parseFlags()
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	httpPublisher := publisher.NewHTTPPublisher(addr.String())
	a, err := agent.New(time.Duration(pollInterval)*time.Second, time.Duration(reportInterval)*time.Second, logger, httpPublisher)

	if err != nil {
		return err
	}
	a.Run()
	return nil
}
