package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/ali-practicum/metron/internal/agent"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	httpPublisher := agent.NewHTTPPublisher("127.0.0.1:8080")
	agent := agent.New(2*time.Second, 10*time.Second, logger, httpPublisher)
	agent.Run()
}
