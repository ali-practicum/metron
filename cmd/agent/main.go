package main

import (
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/ali-practicum/metron/internal/agent"
	"github.com/ali-practicum/metron/internal/agent/publisher"
	"github.com/ali-practicum/metron/internal/config"
)

func main() {
	addr := config.NetAddress{
		Host: "localhost",
		Port: "8080",
	}
	var pollInterval int
	var reportInterval int

	flag.Var(&addr, "a", "Net address host:port")
	flag.IntVar(&pollInterval, "p", 2, "poll interval")
	flag.IntVar(&reportInterval, "r", 10, "report interval")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	httpPublisher := publisher.NewHTTPPublisher(addr.String())
	a := agent.New(time.Duration(pollInterval)*time.Second, time.Duration(reportInterval)*time.Second, logger, httpPublisher)
	a.Run()
}
