package handler

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/ali-practicum/metron/internal/server/service"
	"github.com/ali-practicum/metron/internal/server/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupStorage(t *testing.T, gauges map[string]float64, counters map[string]int64) service.Storage {
	t.Helper()
	storage := storage.NewMemoryStorage()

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

func newTestRequest(method string, params map[string]string) *http.Request {
	// NOTE: we use "/" as a placeholder because these tests bypass
	// the router and set path parameters manually.
	request := httptest.NewRequest(method, "/", nil)

	for key, value := range params {
		request.SetPathValue(key, value)
	}

	return request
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
			request := newTestRequest(http.MethodGet, nil)
			storage := setupStorage(t, tt.gauges, tt.counters)

			c, err := service.NewCollector(storage)
			require.NoError(t, err)
			w := httptest.NewRecorder()

			logger := slog.New(slog.DiscardHandler)
			h := GetMetrics(c, logger)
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
		{
			name:       "returns 400 when the metric name is empty",
			metricType: service.Gauge,
			metricName: "",
			want: want{
				statusCode:   http.StatusBadRequest,
				contentType:  "text/plain",
				responseBody: "validation error: metric name is empty\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := newTestRequest(http.MethodGet, map[string]string{
				"metricType": string(tt.metricType),
				"metricName": tt.metricName,
			})

			storage := setupStorage(t, tt.gauges, tt.counters)

			c, err := service.NewCollector(storage)
			require.NoError(t, err)
			w := httptest.NewRecorder()

			logger := slog.New(slog.DiscardHandler)
			h := GetMetric(c, logger)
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
func TestUpdateMetric(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		metricValue string
		metricType  service.MetricType
	}

	tests := []struct {
		name        string
		metricType  service.MetricType
		metricName  string
		metricValue string
		gauges      map[string]float64
		counters    map[string]int64
		want        want
	}{
		{
			name:        "creates a new counter metric",
			metricType:  service.Counter,
			metricName:  "PollCount",
			metricValue: "1",
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain",
				metricValue: "1",
				metricType:  service.Counter,
			},
		},
		{
			name:        "increments an existing counter metric",
			metricType:  service.Counter,
			metricName:  "PollCount",
			metricValue: "1",
			counters: map[string]int64{
				"PollCount": 1,
			},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain",
				metricValue: "2",
				metricType:  service.Counter,
			},
		},
		{
			name:        "rejects an invalid counter value without changing the metric",
			metricType:  service.Counter,
			metricName:  "PollCount",
			metricValue: "hello",
			counters: map[string]int64{
				"PollCount": 1,
			},
			want: want{
				statusCode:  http.StatusBadRequest,
				contentType: "text/plain",
				metricValue: "1",
				metricType:  service.Counter,
			},
		},
		{
			name:        "rejects a fractional counter value",
			metricType:  service.Counter,
			metricName:  "PollCount",
			metricValue: "1.111",
			counters: map[string]int64{
				"PollCount": 1,
			},
			want: want{
				statusCode:  http.StatusBadRequest,
				contentType: "text/plain",
				metricValue: "1",
				metricType:  service.Counter,
			},
		},
		{
			name:        "rejects an invalid metric type",
			metricType:  "invalid",
			metricName:  "PollCount",
			metricValue: "2",
			counters: map[string]int64{
				"PollCount": 1,
			},
			want: want{
				statusCode:  http.StatusBadRequest,
				contentType: "text/plain",
				metricValue: "1",
				metricType:  service.Counter,
			},
		},
		{
			name:        "creates a new gauge metric",
			metricType:  service.Gauge,
			metricName:  "RandomValue",
			metricValue: "1.5",
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain",
				metricValue: "1.5",
				metricType:  service.Gauge,
			},
		},
		{
			name:        "replaces the value of an existing gauge metric",
			metricType:  service.Gauge,
			metricName:  "RandomValue",
			metricValue: "2.5",
			gauges: map[string]float64{
				"RandomValue": 1.5,
			},
			want: want{
				statusCode:  http.StatusOK,
				contentType: "text/plain",
				metricValue: "2.5",
				metricType:  service.Gauge,
			},
		},
		{
			name:        "rejects an invalid gauge value without changing the metric",
			metricType:  service.Gauge,
			metricName:  "RandomValue",
			metricValue: "invalid",
			gauges: map[string]float64{
				"RandomValue": 1.5,
			},
			want: want{
				statusCode:  http.StatusBadRequest,
				contentType: "text/plain",
				metricValue: "1.5",
				metricType:  service.Gauge,
			},
		},
		{
			name:        "rejects an empty metric value without changing the metric",
			metricType:  service.Gauge,
			metricName:  "RandomValue",
			metricValue: "",
			gauges: map[string]float64{
				"RandomValue": 1.5,
			},
			want: want{
				statusCode:  http.StatusBadRequest,
				contentType: "text/plain",
				metricValue: "1.5",
				metricType:  service.Gauge,
			},
		},
		{
			name:        "rejects an empty metric name without changing the metric",
			metricType:  service.Gauge,
			metricName:  "",
			metricValue: "42.5",
			gauges: map[string]float64{
				"": 1.5,
			},
			want: want{
				statusCode:  http.StatusBadRequest,
				contentType: "text/plain",
				metricValue: "1.5",
				metricType:  service.Gauge,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := newTestRequest(http.MethodPost, map[string]string{
				"metricType":  string(tt.metricType),
				"metricName":  tt.metricName,
				"metricValue": tt.metricValue,
			})

			storage := setupStorage(t, tt.gauges, tt.counters)

			c, err := service.NewCollector(storage)
			require.NoError(t, err)

			w := httptest.NewRecorder()

			logger := slog.New(slog.DiscardHandler)
			h := UpdateMetric(c, logger)
			h(w, request)

			res := w.Result()
			defer res.Body.Close()

			require.Equal(t, tt.want.statusCode, res.StatusCode)
			assert.Contains(t, res.Header.Get("Content-Type"), tt.want.contentType)

			var got string

			switch tt.want.metricType {
			case service.Gauge:
				val, ok, err := storage.GetGauge(tt.metricName)
				require.NoError(t, err)
				require.True(t, ok)

				got = strconv.FormatFloat(val, 'f', -1, 64)

			case service.Counter:
				val, ok, err := storage.GetCounter(tt.metricName)
				require.NoError(t, err)
				require.True(t, ok)

				got = strconv.FormatInt(val, 10)

			default:
				t.Fatalf("unexpected metric type: %s", tt.want.metricType)
			}

			assert.Equal(t, tt.want.metricValue, got)
		})
	}
}
