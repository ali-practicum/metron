package publisher

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/ali-practicum/metron/internal/agent"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPublishCounters(t *testing.T) {
	tests := []struct {
		name           string
		responseStatus int
		closeServer    bool
		wantErr        error
		counterMetrics agent.CounterMetrics
	}{
		{
			name:           "publishes counter metrics",
			responseStatus: http.StatusOK,
			counterMetrics: agent.CounterMetrics{"PollCount": 1, "SecondCount": 2},
		},
		{
			name:           "returns error on non-ok response",
			responseStatus: http.StatusBadRequest,
			counterMetrics: agent.CounterMetrics{"PollCount": 1},
			wantErr:        agent.ErrMetricPublishFailed,
		},
		{
			name:           "returns error on transport failure",
			counterMetrics: agent.CounterMetrics{"PollCount": 1},
			closeServer:    true,
			wantErr:        agent.ErrMetricPublishFailed,
		},
		{
			name:           "skips publication for empty metrics",
			counterMetrics: agent.CounterMetrics{},
		},
		{
			name: "skips publication for nil metrics",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			wantPaths := make([]string, 0, len(tt.counterMetrics))
			for k, v := range tt.counterMetrics {
				val := strconv.FormatInt(v, 10)
				wantPaths = append(wantPaths, fmt.Sprintf("/update/counter/%s/%s", k, val))
			}

			gotPaths := make([]string, 0, len(tt.counterMetrics))
			gotContentTypes := make([]string, 0, len(tt.counterMetrics))

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				gotPaths = append(gotPaths, r.URL.Path)
				gotContentTypes = append(gotContentTypes, r.Header.Get("Content-Type"))
				mu.Unlock()
				w.WriteHeader(tt.responseStatus)
			}))

			if tt.closeServer {
				server.Close()
			} else {
				t.Cleanup(server.Close)
			}

			p := NewHTTPPublisher(server.Listener.Addr().String())

			err := p.PublishCounters(tt.counterMetrics)

			mu.Lock()
			defer mu.Unlock()

			if len(tt.counterMetrics) == 0 {
				require.NoError(t, err)
				assert.Empty(t, gotPaths)
				assert.Empty(t, gotContentTypes)
				return
			}

			if tt.closeServer {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			assert.ElementsMatch(t, wantPaths, gotPaths)

			require.Len(t, gotContentTypes, len(tt.counterMetrics))
			for _, ct := range gotContentTypes {
				assert.Equal(t, "text/plain", ct)
			}

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
		})
	}
}
