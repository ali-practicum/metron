package agent

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakePublisher struct {
	publishCounterError error
	publishGaugeError   error
	mu                  sync.RWMutex
	gauges              GaugeMetrics
	counters            CounterMetrics
}

func newFakePublisher() *fakePublisher {
	return &fakePublisher{
		gauges:   make(GaugeMetrics),
		counters: make(CounterMetrics),
	}
}

func (p *fakePublisher) PublishGauge(gauge GaugeMetrics) error {
	if p.publishGaugeError != nil {
		return p.publishGaugeError
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range gauge {
		p.gauges[k] = v
	}
	return nil
}
func (p *fakePublisher) PublishCounter(counter CounterMetrics) error {
	if p.publishCounterError != nil {
		return p.publishCounterError
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range counter {
		p.counters[k] += v
	}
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
			p := newFakePublisher()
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
