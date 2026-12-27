package agent

import (
	"context"
	"errors"
	"sync"
)

type GaugeMetrics map[string]float64
type CounterMetrics map[string]int64

// MetricsPublisher publishes collected metrics.
type MetricsPublisher interface {
	// PublishGauges publishes gauge values and returns an error
	// if publication fails.
	PublishGauges(ctx context.Context, gauges GaugeMetrics) error

	// PublishCounters publishes counter increments and returns
	// counters whose delivery was not confirmed, along with an error
	// if any publication fails.
	// Successfully published counters must not be included in the result.
	PublishCounters(ctx context.Context, counters CounterMetrics) (CounterMetrics, error)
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

	remaining, countersErr := m.publisher.PublishCounters(ctx, counters)

	if countersErr != nil {
		m.mu.Lock()
		for key, val := range remaining {
			m.counters[key] += val
		}
		m.mu.Unlock()
	}

	gaugesErr := m.publisher.PublishGauges(ctx, gauges)

	return errors.Join(countersErr, gaugesErr)
}
