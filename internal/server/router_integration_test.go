package server_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ali-practicum/metron/internal/server"
	"github.com/ali-practicum/metron/internal/server/service"
	"github.com/ali-practicum/metron/internal/server/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	logger := slog.New(slog.DiscardHandler)
	storage := storage.NewMemoryStorage()
	c, err := service.NewCollector(storage)

	require.NoError(t, err)

	r := server.NewRouter(c, logger)
	s := httptest.NewServer(r)

	s.Client().CheckRedirect = func(
		req *http.Request,
		via []*http.Request,
	) error {
		return http.ErrUseLastResponse
	}

	t.Cleanup(s.Close)

	return s
}

func TestRouter(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		path           string
		setupPath      string
		wantBody       string
		wantStatusCode int
	}{
		{
			name:           "update gauge",
			method:         http.MethodPost,
			path:           "/update/gauge/Alloc/42.5",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "update counter",
			method:         http.MethodPost,
			path:           "/update/counter/PollCount/1",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "invalid method",
			method:         http.MethodGet,
			path:           "/update/gauge/Alloc/42.5",
			wantStatusCode: http.StatusMethodNotAllowed,
		},
		{
			name:           "missing value",
			method:         http.MethodPost,
			path:           "/update/gauge/Alloc",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "extra path segment",
			method:         http.MethodPost,
			path:           "/update/gauge/Alloc/42.5/extra",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "trailing slash",
			method:         http.MethodPost,
			path:           "/update/gauge/Alloc/42.5/",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "empty metric name",
			method:         http.MethodPost,
			path:           "/update/gauge//42.5",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "empty metric type",
			method:         http.MethodPost,
			path:           "/update//Alloc/42.5",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "unknown route",
			method:         http.MethodPost,
			path:           "/updates/gauge/Alloc/42.5",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "get gauge",
			method:         http.MethodGet,
			setupPath:      "/update/gauge/Alloc/42.5",
			path:           "/value/gauge/Alloc",
			wantBody:       "42.5",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "get counter",
			method:         http.MethodGet,
			setupPath:      "/update/counter/PollCount/1",
			path:           "/value/counter/PollCount",
			wantBody:       "1",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "get non-existent metric",
			method:         http.MethodGet,
			path:           "/value/gauge/Unknown",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "get metric with invalid method",
			method:         http.MethodPost,
			path:           "/value/gauge/Alloc",
			wantStatusCode: http.StatusMethodNotAllowed,
		},
		{
			name:           "get metric with missing name",
			method:         http.MethodGet,
			path:           "/value/gauge",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "get metric with extra path segment",
			method:         http.MethodGet,
			path:           "/value/gauge/Alloc/extra",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "get metric with trailing slash",
			method:         http.MethodGet,
			path:           "/value/gauge/Alloc/",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "get metric with empty name",
			method:         http.MethodGet,
			path:           "/value/gauge/",
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "get metric with empty type",
			method:         http.MethodGet,
			path:           "/value//Alloc",
			wantStatusCode: http.StatusNotFound,
		},

		{
			name:           "get index",
			method:         http.MethodGet,
			path:           "/",
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "get index with invalid method",
			method:         http.MethodPost,
			path:           "/",
			wantStatusCode: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			client := s.Client()

			if tt.setupPath != "" {
				resp, err := client.Post(s.URL+tt.setupPath, "", nil)
				require.NoError(t, err)
				defer resp.Body.Close()

				require.Equal(t, http.StatusOK, resp.StatusCode)
			}

			req, err := http.NewRequest(tt.method, s.URL+tt.path, nil)

			require.NoError(t, err)
			resp, err := client.Do(req)

			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.wantStatusCode, resp.StatusCode)

			if tt.wantBody != "" {
				body, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				assert.Equal(t, tt.wantBody, string(body))
			}
		})
	}
}
