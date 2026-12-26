package server

import (
	"log/slog"
	"net/http"

	"github.com/ali-practicum/metron/internal/server/handler"
	"github.com/go-chi/chi/v5"
)

func NewRouter(c handler.Collector, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(handler.RejectDoubleSlashes)
	r.Post("/update/{metricType}/{metricName}/{metricValue}", handler.UpdateMetric(c, logger))
	r.Get("/value/{metricType}/{metricName}", handler.GetMetric(c, logger))
	r.Get("/", handler.GetMetrics(c, logger))
	return r
}
