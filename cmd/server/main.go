package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/ali-practicum/metron/internal/config"
	"github.com/ali-practicum/metron/internal/server"
	"github.com/ali-practicum/metron/internal/server/repository"
	"github.com/ali-practicum/metron/internal/server/service"
)

func main() {
	addr := config.NetAddress{
		Host: "localhost",
		Port: "8080",
	}
	flag.Var(&addr, "a", "Net address host:port")
	flag.Parse()

	storage := repository.NewMemoryStorage()
	c := service.NewCollector(storage)
	r := server.NewRouter(c)
	err := http.ListenAndServe(addr.String(), r)

	if err != nil {
		log.Fatal(err)
	}
}
