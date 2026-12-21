package main

import (
	"flag"

	"github.com/ali-practicum/metron/internal/config"
)

var addr config.NetAddress = config.NetAddress{
	Host: "localhost",
	Port: "8080",
}

func parseFlags() {
	flag.Var(&addr, "a", "Net address host:port")
	flag.Parse()
}
