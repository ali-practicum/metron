package agent

import (
	"context"
	"errors"
	"sync"
)

type GaugeMetrics map[string]float64
type CounterMetrics map[string]int64

type MetricsPublisher interface {
	PublishGauges(ctx context.Context, gauges GaugeMetrics) error
	PublishCounters(ctx context.Context, counters CounterMetrics) error
}

type metrics struct {
	publisher MetricsPublisher

	mu       sync.Mutex
	gauges   GaugeMetrics
	counters CounterMetrics
}

func (m *metrics) collect(gauges GaugeMetrics) {
	m.mu.Lock()
	m.counters["PollCount"]++
	m.gauges = gauges
	m.mu.Unlock()
}

func (m *metrics) publish(ctx context.Context) error {
	m.mu.Lock()
	counters := m.counters
	gauges := m.gauges
	m.counters = make(CounterMetrics)

	m.mu.Unlock()

	countersErr := m.publisher.PublishCounters(ctx, counters)

	if countersErr != nil {
		m.mu.Lock()
		for key, val := range counters {
			m.counters[key] += val
		}
		m.mu.Unlock()
	}

	gaugesErr := m.publisher.PublishGauges(ctx, gauges)

	return errors.Join(countersErr, gaugesErr)
}
