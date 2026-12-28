package agent

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakePublisher struct {
	publishCountersError error
	publishGaugesError   error
	counterErrors        map[string]error
	mu                   sync.RWMutex
	gauges               GaugeMetrics
	counters             CounterMetrics
}

var _ MetricsPublisher = (*fakePublisher)(nil)

func newFakePublisher(publishCountersError, publishGaugesError error) *fakePublisher {
	return &fakePublisher{
		publishCountersError: publishCountersError,
		publishGaugesError:   publishGaugesError,
		gauges:               make(GaugeMetrics),
		counters:             make(CounterMetrics),
	}
}

func (p *fakePublisher) PublishGauges(_ context.Context, gauges GaugeMetrics) error {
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

func (p *fakePublisher) PublishCounters(
	_ context.Context,
	counters CounterMetrics,
) (CounterMetrics, error) {
	if p.publishCountersError != nil {
		return counters, p.publishCountersError
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	remaining := make(CounterMetrics)
	var publishErr error

	for k, v := range counters {
		if err := p.counterErrors[k]; err != nil {
			remaining[k] = v
			publishErr = errors.Join(publishErr, err)
			continue
		}

		p.counters[k] += v
	}

	return remaining, publishErr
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
			p := newFakePublisher(nil, nil)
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

func TestMetricsPublish(t *testing.T) {
	type want struct {
		agentGauges   GaugeMetrics
		agentCounters CounterMetrics

		publishGauges   GaugeMetrics
		publishCounters CounterMetrics
	}

	errPublishGauges := errors.New("failed to publish gauges")
	errPublishCounters := errors.New("failed to publish counters")

	tests := []struct {
		name                 string
		gauges               []GaugeMetrics
		want                 want
		publishGaugesError   error
		publishCountersError error
	}{
		{
			name: "publishes counters and gauges successfully",
			gauges: []GaugeMetrics{
				{"Alloc": 100, "HeapAlloc": 200},
			},
			want: want{
				agentGauges:     GaugeMetrics{"Alloc": 100, "HeapAlloc": 200},
				agentCounters:   CounterMetrics{},
				publishGauges:   GaugeMetrics{"Alloc": 100, "HeapAlloc": 200},
				publishCounters: CounterMetrics{"PollCount": 1},
			},
		},
		{
			name: "restores counters when counter publication fails",
			gauges: []GaugeMetrics{
				{"Alloc": 100, "HeapAlloc": 200},
			},
			publishCountersError: errPublishGauges,
			want: want{
				agentGauges:     GaugeMetrics{"Alloc": 100, "HeapAlloc": 200},
				agentCounters:   CounterMetrics{"PollCount": 1},
				publishGauges:   GaugeMetrics{"Alloc": 100, "HeapAlloc": 200},
				publishCounters: CounterMetrics{},
			},
		},
		{
			name: "keeps counters published when gauge publication fails",
			gauges: []GaugeMetrics{
				{"Alloc": 100, "HeapAlloc": 200},
			},
			publishGaugesError: errPublishCounters,
			want: want{
				agentGauges:     GaugeMetrics{"Alloc": 100, "HeapAlloc": 200},
				agentCounters:   CounterMetrics{},
				publishGauges:   GaugeMetrics{},
				publishCounters: CounterMetrics{"PollCount": 1},
			},
		},
		{
			name: "returns both errors when both publications fail",
			gauges: []GaugeMetrics{
				{"Alloc": 100, "HeapAlloc": 200},
			},
			publishGaugesError:   errPublishCounters,
			publishCountersError: errPublishGauges,
			want: want{
				agentGauges:     GaugeMetrics{"Alloc": 100, "HeapAlloc": 200},
				agentCounters:   CounterMetrics{"PollCount": 1},
				publishGauges:   GaugeMetrics{},
				publishCounters: CounterMetrics{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newFakePublisher(tt.publishCountersError, tt.publishGaugesError)
			m := &metrics{
				publisher: p,
				counters:  make(CounterMetrics),
			}

			for _, gauges := range tt.gauges {
				m.collect(gauges)
			}

			err := m.publish(t.Context())

			if tt.publishCountersError != nil {
				assert.ErrorIs(t, err, tt.publishCountersError)
			}

			if tt.publishGaugesError != nil {
				assert.ErrorIs(t, err, tt.publishGaugesError)
			}

			if tt.publishCountersError == nil && tt.publishGaugesError == nil {
				assert.NoError(t, err)
			}

			assert.Equal(t, tt.want.agentGauges, m.gauges)
			assert.Equal(t, tt.want.agentCounters, m.counters)

			assert.Equal(t, tt.want.publishGauges, p.gauges)
			assert.Equal(t, tt.want.publishCounters, p.counters)
		})
	}
}

func TestMetricsPublishPartialFailure(t *testing.T) {
	p := newFakePublisher(nil, nil)

	p.counterErrors = map[string]error{
		"SecondCount": ErrMetricPublishFailed,
	}

	m := &metrics{
		publisher: p,
		gauges:    make(GaugeMetrics),
		counters: CounterMetrics{
			"PollCount":   1,
			"SecondCount": 2,
			"ThirdCount":  3,
		},
	}

	err := m.publish(context.Background())

	assert.ErrorIs(t, err, ErrMetricPublishFailed)

	assert.Equal(t, CounterMetrics{"SecondCount": 2}, m.counters)

	assert.Equal(t, CounterMetrics{
		"PollCount":  1,
		"ThirdCount": 3,
	}, p.counters)
}
