package agent

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakePublisher struct {
	publishCountersError error
	publishGaugesError   error
	mu                   sync.RWMutex
	gauges               GaugeMetrics
	counters             CounterMetrics
}

func newFakePublisher() *fakePublisher {
	return &fakePublisher{
		gauges:   make(GaugeMetrics),
		counters: make(CounterMetrics),
	}
}

func (p *fakePublisher) PublishGauges(gauges GaugeMetrics) error {
	if p.publishGaugesError != nil {
		return p.publishGaugesError
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range gauges {
		p.gauges[k] = v
	}
	return nil
}
func (p *fakePublisher) PublishCounters(counters CounterMetrics) error {
	if p.publishCountersError != nil {
		return p.publishCountersError
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range counters {
		p.counters[k] += v
	}
	return nil
}

func TestMetricsCollect(t *testing.T) {
	type want struct {
		gauges   GaugeMetrics
		counters CounterMetrics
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
				counters:  make(CounterMetrics),
			}

			for _, gauges := range tt.gauges {
				m.collect(gauges)
			}

			assert.Equal(t, tt.want.gauges, m.gauges)
			assert.Equal(t, tt.want.counters, m.counters)
		})
	}
}
