package main

import (
	"log"
	"net/http"

	"github.com/ali-practicum/metron/internal/server"
	"github.com/ali-practicum/metron/internal/server/repository"
	"github.com/ali-practicum/metron/internal/server/service"
)

func main() {
	parseFlags()
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	storage := repository.NewMemoryStorage()
	c, err := service.NewCollector(storage)
	if err != nil {
		return err
	}
	r := server.NewRouter(c)
	return http.ListenAndServe(addr.String(), r)
}
