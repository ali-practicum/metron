package main

import (
	"flag"

	"github.com/ali-practicum/metron/internal/config"
)

var (
	addr config.NetAddress = config.NetAddress{
		Host: "localhost",
		Port: "8080",
	}
	pollInterval   int
	reportInterval int
)

func parseFlags() {
	flag.Var(&addr, "a", "Net address host:port")
	flag.IntVar(&pollInterval, "p", 2, "poll interval")
	flag.IntVar(&reportInterval, "r", 10, "report interval")
	flag.Parse()
}
