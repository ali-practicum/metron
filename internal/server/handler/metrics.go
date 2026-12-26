package handler

import (
	"bytes"
	"errors"
	"html/template"
	"net/http"

	"embed"

	"github.com/ali-practicum/metron/internal/server/service"
)

type Collector interface {
	Get(metric service.MetricGet) (string, error)
	GetAll() ([]service.MetricValue, error)
	Update(metric service.MetricUpdate) error
}

//go:embed views/*.html
var views embed.FS

func GetMetrics(c Collector) func(http.ResponseWriter, *http.Request) {
	tpl := template.Must(template.ParseFS(views, "views/metrics.html"))
	return func(w http.ResponseWriter, r *http.Request) {
		m, err := c.GetAll()

		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		var buf bytes.Buffer

		if err := tpl.Execute(&buf, m); err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		w.Write(buf.Bytes())
	}
}

func GetMetric(c Collector) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		metricType := r.PathValue("metricType")
		metricName := r.PathValue("metricName")

		metricGet := service.MetricGet{
			Type: service.MetricType(metricType),
			Name: metricName,
		}

		val, err := c.Get(metricGet)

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

		w.Write([]byte(val))
	}
}

func UpdateMetric(c Collector) func(http.ResponseWriter, *http.Request) {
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

		err := c.Update(metricUpdate)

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
