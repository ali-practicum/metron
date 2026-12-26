package main

import (
	"flag"

	"github.com/ali-practicum/metron/internal/config"
)

type Config struct {
	Addr config.NetAddress
}

func parseFlags(args []string) (Config, error) {
	cfg := Config{
		Addr: config.NetAddress{
			Host: "localhost",
			Port: "8080",
		},
	}

	f := flag.NewFlagSet("server", flag.ContinueOnError)

	f.Var(&cfg.Addr, "a", "Net address host:port")

	if err := f.Parse(args); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
