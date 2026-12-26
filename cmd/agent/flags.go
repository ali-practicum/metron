package main

import (
	"flag"

	"github.com/ali-practicum/metron/internal/config"
)

type Config struct {
	Addr           config.NetAddress
	PollInterval   int
	ReportInterval int
}

func parseFlags(args []string) (Config, error) {
	cfg := Config{
		Addr: config.NetAddress{
			Host: "localhost",
			Port: "8080",
		},
	}

	f := flag.NewFlagSet("agent", flag.ContinueOnError)
	f.Var(&cfg.Addr, "a", "Net address host:port")
	f.IntVar(&cfg.PollInterval, "p", 2, "poll interval")
	f.IntVar(&cfg.ReportInterval, "r", 10, "report interval")

	if err := f.Parse(args); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
