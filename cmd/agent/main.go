package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/ali-practicum/metron/internal/agent"
	"github.com/ali-practicum/metron/internal/agent/publisher"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	httpPublisher := publisher.NewHTTPPublisher("127.0.0.1:8080")
	a := agent.New(2*time.Second, 10*time.Second, logger, httpPublisher)
	a.Run()
}
