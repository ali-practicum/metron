package publisher

import (
	"context"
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
	publish func(context.Context, *httpPublisher) error,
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

	err := publish(t.Context(), p)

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
		publish        func(ctx context.Context, p *httpPublisher) error
		wantPaths      []string
	}{
		{
			name:           "publishes counter metrics",
			responseStatus: http.StatusOK,
			wantPaths: []string{
				"/update/counter/PollCount/1",
				"/update/counter/SecondCount/2",
			},
			publish: func(ctx context.Context, p *httpPublisher) error {
				_, err := p.PublishCounters(ctx, agent.CounterMetrics{"PollCount": 1, "SecondCount": 2})
				return err
			},
		},
		{
			name:           "publishes gauge metrics",
			responseStatus: http.StatusOK,
			wantPaths: []string{
				"/update/gauge/Alloc/100",
				"/update/gauge/HeapAlloc/200",
			},
			publish: func(ctx context.Context, p *httpPublisher) error {
				return p.PublishGauges(ctx, agent.GaugeMetrics{"Alloc": 100, "HeapAlloc": 200})
			},
		},
		{
			name:           "returns error on non-ok response",
			responseStatus: http.StatusBadRequest,
			wantErr:        agent.ErrMetricPublishFailed,
			wantPaths: []string{
				"/update/counter/PollCount/1",
			},
			publish: func(ctx context.Context, p *httpPublisher) error {
				_, err := p.PublishCounters(ctx, agent.CounterMetrics{"PollCount": 1})
				return err
			},
		},
		{
			name:        "returns error on transport failure",
			closeServer: true,
			wantErr:     agent.ErrMetricPublishFailed,
			wantPaths: []string{
				"/update/counter/PollCount/1",
			},
			publish: func(ctx context.Context, p *httpPublisher) error {
				_, err := p.PublishCounters(ctx, agent.CounterMetrics{"PollCount": 1})
				return err
			},
		},
		{
			name: "skips publication for empty metrics",
			publish: func(ctx context.Context, p *httpPublisher) error {
				_, err := p.PublishCounters(ctx, agent.CounterMetrics{})
				return err
			},
		},
		{
			name: "skips publication for nil metrics",
			publish: func(ctx context.Context, p *httpPublisher) error {
				_, err := p.PublishCounters(ctx, nil)
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testPublish(t, tt.responseStatus, tt.closeServer, tt.wantErr, tt.wantPaths, tt.publish)
		})
	}
}

func TestPublishCanceledContext(t *testing.T) {
	tests := []struct {
		name    string
		publish func(ctx context.Context, p *httpPublisher) error
	}{
		{
			name: "PublishCounters",
			publish: func(ctx context.Context, p *httpPublisher) error {
				_, err := p.PublishCounters(ctx, agent.CounterMetrics{"PollCount": 1})
				return err
			},
		},
		{
			name: "PublishGauges",
			publish: func(ctx context.Context, p *httpPublisher) error {
				return p.PublishGauges(ctx, agent.GaugeMetrics{"Alloc": 100, "HeapAlloc": 200})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Error("unexpected request with canceled context")
				w.WriteHeader(http.StatusBadRequest)
			}))

			t.Cleanup(server.Close)

			p := NewHTTPPublisher(server.URL)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			err := tt.publish(ctx, p)

			require.ErrorIs(t, err, agent.ErrMetricPublishFailed)
			require.ErrorIs(t, err, context.Canceled)
		})
	}
}

func TestPublishCountersPartialFailure(t *testing.T) {
	var mu sync.Mutex
	var gotPaths []string

	wantPaths := []string{
		"/update/counter/PollCount/1",
		"/update/counter/SecondCount/2",
		"/update/counter/ThirdCount/3",
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			gotPaths = append(gotPaths, r.URL.Path)
			mu.Unlock()

			if r.URL.Path == "/update/counter/SecondCount/2" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
		},
	))
	t.Cleanup(server.Close)

	p := NewHTTPPublisher(server.URL)

	counters := agent.CounterMetrics{
		"PollCount":   1,
		"SecondCount": 2,
		"ThirdCount":  3,
	}

	remaining, err := p.PublishCounters(context.Background(), counters)

	require.ErrorIs(t, err, agent.ErrMetricPublishFailed)

	mu.Lock()
	assert.ElementsMatch(t, wantPaths, gotPaths)
	mu.Unlock()
	assert.Equal(t, agent.CounterMetrics{"SecondCount": 2}, remaining)
}
