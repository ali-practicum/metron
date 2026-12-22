package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type stubPublisher struct{}

func (p *stubPublisher) PublishGauge(gauge GaugeMetrics) error {
	return nil
}
func (p *stubPublisher) PublishCounter(counter CounterMetrics) error {
	return nil
}

func TestMetricsCollect(t *testing.T) {
	type want struct {
		gauge   GaugeMetrics
		counter CounterMetrics
	}

	tests := []struct {
		name   string
		gauges []GaugeMetrics
		want   want
	}{
		{
			name:   "increments PollCount when collecting empty gauge metrics",
			gauges: []GaugeMetrics{{}},
			want: want{
				GaugeMetrics{},
				CounterMetrics{
					"PollCount": 1,
				},
			},
		},
		{
			name:   "increments PollCount when collecting multiple gauge metrics",
			gauges: []GaugeMetrics{{}, {}},
			want: want{
				GaugeMetrics{},
				CounterMetrics{
					"PollCount": 2,
				},
			},
		},
		{
			name: "replaces previous gauge metrics with the latest snapshot",
			gauges: []GaugeMetrics{
				{"Alloc": 100, "HeapAlloc": 200},
				{"Alloc": 300},
			},
			want: want{
				GaugeMetrics{"Alloc": 300},
				CounterMetrics{
					"PollCount": 2,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &stubPublisher{}
			m := &metrics{
				publisher: p,
				counter:   make(CounterMetrics),
			}

			for _, gauge := range tt.gauges {
				m.collect(gauge)
			}

			assert.Equal(t, tt.want.gauge, m.gauge)
			assert.Equal(t, tt.want.counter, m.counter)
		})
	}
}
