package publisher

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/ali-practicum/metron/internal/agent"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testPublish(
	t *testing.T,
	responseStatus int,
	closeServer bool,
	wantErr error,
	wantPaths []string,
	publish func(*httpPublisher) error,
) {
	t.Helper()

	var mu sync.Mutex

	gotMethods := make([]string, 0, len(wantPaths))
	gotPaths := make([]string, 0, len(wantPaths))
	gotContentTypes := make([]string, 0, len(wantPaths))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotMethods = append(gotMethods, r.Method)
		gotPaths = append(gotPaths, r.URL.Path)
		gotContentTypes = append(gotContentTypes, r.Header.Get("Content-Type"))
		mu.Unlock()
		w.WriteHeader(responseStatus)
	}))

	if closeServer {
		server.Close()
	} else {
		t.Cleanup(server.Close)
	}

	p := NewHTTPPublisher(server.URL)

	err := publish(p)

	mu.Lock()
	defer mu.Unlock()

	if closeServer {
		require.ErrorIs(t, err, wantErr)
		return
	}

	if len(wantPaths) == 0 {
		require.NoError(t, err)
		assert.Empty(t, gotPaths)
		assert.Empty(t, gotContentTypes)
		return
	}

	require.Len(t, gotMethods, len(wantPaths))
	for _, method := range gotMethods {
		assert.Equal(t, http.MethodPost, method)
	}

	assert.ElementsMatch(t, wantPaths, gotPaths)

	require.Len(t, gotContentTypes, len(wantPaths))
	for _, contentType := range gotContentTypes {
		assert.Equal(t, "text/plain", contentType)
	}

	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}

	require.NoError(t, err)
}

func TestPublish(t *testing.T) {
	tests := []struct {
		name           string
		responseStatus int
		closeServer    bool
		wantErr        error
		publish        func(p *httpPublisher) error
		wantPaths      []string
	}{
		{
			name:           "publishes counter metrics",
			responseStatus: http.StatusOK,
			wantPaths: []string{
				"/update/counter/PollCount/1",
				"/update/counter/SecondCount/2",
			},
			publish: func(p *httpPublisher) error {
				return p.PublishCounters(agent.CounterMetrics{"PollCount": 1, "SecondCount": 2})
			},
		},
		{
			name:           "publishes gauge metrics",
			responseStatus: http.StatusOK,
			wantPaths: []string{
				"/update/gauge/Alloc/100",
				"/update/gauge/HeapAlloc/200",
			},
			publish: func(p *httpPublisher) error {
				return p.PublishGauges(agent.GaugeMetrics{"Alloc": 100, "HeapAlloc": 200})
			},
		},
		{
			name:           "returns error on non-ok response",
			responseStatus: http.StatusBadRequest,
			wantErr:        agent.ErrMetricPublishFailed,
			wantPaths: []string{
				"/update/counter/PollCount/1",
			},
			publish: func(p *httpPublisher) error {
				return p.PublishCounters(agent.CounterMetrics{"PollCount": 1})
			},
		},
		{
			name:        "returns error on transport failure",
			closeServer: true,
			wantErr:     agent.ErrMetricPublishFailed,
			wantPaths: []string{
				"/update/counter/PollCount/1",
			},
			publish: func(p *httpPublisher) error {
				return p.PublishCounters(agent.CounterMetrics{"PollCount": 1})
			},
		},
		{
			name: "skips publication for empty metrics",
			publish: func(p *httpPublisher) error {
				return p.PublishCounters(agent.CounterMetrics{})
			},
		},
		{
			name: "skips publication for nil metrics",
			publish: func(p *httpPublisher) error {
				return p.PublishCounters(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testPublish(t, tt.responseStatus, tt.closeServer, tt.wantErr, tt.wantPaths, tt.publish)
		})
	}
}
