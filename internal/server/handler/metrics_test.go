package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ali-practicum/metron/internal/server/repository"
	"github.com/ali-practicum/metron/internal/server/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
			storage := repository.NewMemoryStorage()

			for key, val := range tt.counters {
				_, err := storage.AddCounter(key, val)
				require.NoError(t, err)
			}

			for key, val := range tt.gauges {
				err := storage.SetGauge(key, val)
				require.NoError(t, err)
			}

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
