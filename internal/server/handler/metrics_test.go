package handler

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ali-practicum/metron/internal/server/repository"
	"github.com/ali-practicum/metron/internal/server/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupStorage(t *testing.T, gauges map[string]float64, counters map[string]int64) service.Storage {
	t.Helper()
	storage := repository.NewMemoryStorage()

	for key, val := range gauges {
		err := storage.SetGauge(key, val)
		require.NoError(t, err)
	}

	for key, val := range counters {
		_, err := storage.AddCounter(key, val)
		require.NoError(t, err)
	}

	return storage
}

func TestGetMetrics(t *testing.T) {
	type want struct {
		statusCode     int
		contentType    string
		containsInBody []string
	}

	tests := []struct {
		name     string
		gauges   map[string]float64
		counters map[string]int64
		want     want
	}{
		{
			name: "returns an HTML page without metrics",
			want: want{
				statusCode:     http.StatusOK,
				contentType:    "text/html",
				containsInBody: []string{"No metrics available"},
			},
		},
		{
			name: "returns an HTML page with metrics",
			gauges: map[string]float64{
				"RandomValue": 11.1,
			},
			counters: map[string]int64{
				"PollCount": 1,
			},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/html",
				containsInBody: []string{
					"RandomValue (gauge): 11.1",
					"PollCount (counter): 1",
				},
			},
		},
		{
			name: "returns an HTML page with metrics of different types sharing the same name",
			gauges: map[string]float64{
				"Requests": 3,
			},
			counters: map[string]int64{
				"Requests": 150,
			},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/html",
				containsInBody: []string{
					"Requests (gauge): 3",
					"Requests (counter): 150",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			storage := setupStorage(t, tt.gauges, tt.counters)

			c := service.NewCollector(storage)
			w := httptest.NewRecorder()

			h := GetMetrics(c)
			h(w, request)

			res := w.Result()
			defer res.Body.Close()

			resBody, err := io.ReadAll(res.Body)

			require.NoError(t, err)

			require.Equal(t, tt.want.statusCode, res.StatusCode)
			assert.Contains(t, res.Header.Get("Content-Type"), tt.want.contentType)

			for _, v := range tt.want.containsInBody {
				assert.Contains(t, string(resBody), v, "response must contain %q", v)
			}
		})
	}
}

func TestGetMetric(t *testing.T) {
	type want struct {
		statusCode   int
		contentType  string
		responseBody string
	}

	tests := []struct {
		name       string
		metricType service.MetricType
		metricName string
		gauges     map[string]float64
		counters   map[string]int64
		want       want
	}{
		{
			name:       "returns a value of the gauge metric",
			metricType: service.Gauge,
			metricName: "RandomValue",
			gauges: map[string]float64{
				"RandomValue": 11.1,
			},
			want: want{
				statusCode:   http.StatusOK,
				contentType:  "text/plain",
				responseBody: "11.1",
			},
		},
		{
			name:       "returns a value of the counter metric",
			metricType: service.Counter,
			metricName: "PollCount",
			counters: map[string]int64{
				"PollCount": 1,
			},
			want: want{
				statusCode:   http.StatusOK,
				contentType:  "text/plain",
				responseBody: "1",
			},
		},
		{
			name:       "returns 404 when the metric does not exist",
			metricType: service.Gauge,
			metricName: "test",
			want: want{
				statusCode:   http.StatusNotFound,
				contentType:  "text/plain",
				responseBody: "metric not found\n",
			},
		},
		{
			name:       "returns 400 when the metric type is invalid",
			metricType: "test",
			metricName: "test",
			want: want{
				statusCode:   http.StatusBadRequest,
				contentType:  "text/plain",
				responseBody: "validation error: invalid metric type\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// NOTE: the handler doesn't use the URL path directly.
			// We set it for consistency with the actual HTTP request.
			path := fmt.Sprintf("/value/%s/%s", tt.metricType, tt.metricName)
			request := httptest.NewRequest(http.MethodGet, path, nil)

			// NOTE: since we bypass the router, we have to set
			// the path parameters manually.
			request.SetPathValue("metricType", string(tt.metricType))
			request.SetPathValue("metricName", string(tt.metricName))

			storage := setupStorage(t, tt.gauges, tt.counters)

			c := service.NewCollector(storage)
			w := httptest.NewRecorder()

			h := GetMetric(c)
			h(w, request)

			res := w.Result()
			defer res.Body.Close()

			resBody, err := io.ReadAll(res.Body)

			require.NoError(t, err)

			require.Equal(t, tt.want.statusCode, res.StatusCode, string(resBody))
			assert.Contains(t, res.Header.Get("Content-Type"), tt.want.contentType)
			assert.Equal(t, tt.want.responseBody, string(resBody))
		})
	}
}
