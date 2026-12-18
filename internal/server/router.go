package server

import (
	"net/http"

	"github.com/ali-practicum/metron/internal/server/handler"
	"github.com/go-chi/chi/v5"
)

func NewRouter(s handler.Service) http.Handler {
	r := chi.NewRouter()
	r.Use(handler.RejectDoubleSlashes)
	r.Post("/update/{metricType}/{metricName}/{metricValue}", handler.UpdateMetric(s))
	r.Get("/value/{metricType}/{metricName}", handler.GetMetric(s))
	r.Get("/", handler.GetMetrics(s))
	return r
}
