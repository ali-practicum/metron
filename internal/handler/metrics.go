package handler

import (
	"errors"
	"net/http"

	"github.com/ali-practicum/metron/internal/service"
)

func UpdateMetric(s *service.Service) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		metricType := r.PathValue("metricType")
		metricName := r.PathValue("metricName")
		metricValue := r.PathValue("metricValue")

		metricUpdate := service.MetricUpdate{
			Type:  service.MetricType(metricType),
			Name:  metricName,
			Value: metricValue,
		}

		err := s.Update(r.Context(), metricUpdate)

		if errors.Is(err, service.ErrValidation) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if errors.Is(err, service.ErrMetricNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
