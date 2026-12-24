package server

import (
	"net/http"

	"github.com/ali-practicum/metron/internal/server/handler"
	"github.com/go-chi/chi/v5"
)

func NewRouter(c handler.Collector) http.Handler {
	r := chi.NewRouter()
	r.Use(handler.RejectDoubleSlashes)
	r.Post("/update/{metricType}/{metricName}/{metricValue}", handler.UpdateMetric(c))
	r.Get("/value/{metricType}/{metricName}", handler.GetMetric(c))
	r.Get("/", handler.GetMetrics(c))
	return r
}
