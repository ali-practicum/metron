package main

import (
	"log"
	"net/http"

	"github.com/ali-practicum/metron/internal/handler"
	"github.com/ali-practicum/metron/internal/repository"
	"github.com/ali-practicum/metron/internal/service"
)

func createServerMux(service *service.Service) *http.ServeMux {
	serverMux := http.NewServeMux()
	serverMux.HandleFunc("POST /update/{metricType}/{metricName}/{metricValue}", handler.UpdateMetric(service))
	return serverMux
}

func main() {
	storage := repository.NewMemoryStorage()
	s := service.New(storage)
	serverMux := createServerMux(s)
	err := http.ListenAndServe(`:8080`, handler.RejectDoubleSlashes(serverMux))

	if err != nil {
		log.Fatal(err)
	}
}
