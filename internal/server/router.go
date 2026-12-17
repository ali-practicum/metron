package server

import (
	"net/http"

	"github.com/ali-practicum/metron/internal/server/handler"
	"github.com/ali-practicum/metron/internal/server/service"
)

func NewRouter(s *service.Service) http.Handler {
	serverMux := http.NewServeMux()
	serverMux.HandleFunc("POST /update/{metricType}/{metricName}/{metricValue}", handler.UpdateMetric(s))
	serverMux.HandleFunc("GET /value/{metricType}/{metricName}", handler.GetMetric(s))
	serverMux.HandleFunc("GET /{$}", handler.GetMetrics(s))
	return handler.RejectDoubleSlashes(serverMux)
}
