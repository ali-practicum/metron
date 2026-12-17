package main

import (
	"log"
	"net/http"

	"github.com/ali-practicum/metron/internal/server"
	"github.com/ali-practicum/metron/internal/server/repository"
	"github.com/ali-practicum/metron/internal/server/service"
)

func main() {
	storage := repository.NewMemoryStorage()
	s := service.New(storage)
	r := server.NewRouter(s)
	err := http.ListenAndServe(`:8080`, r)

	if err != nil {
		log.Fatal(err)
	}
}
