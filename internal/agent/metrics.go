package agent

import (
	"errors"
	"sync"
)

type GaugeMetrics map[string]float64
type CounterMetrics map[string]int64

type MetricsPublisher interface {
	PublishGauge(gauge GaugeMetrics) error
	PublishCounter(counter CounterMetrics) error
}

type metrics struct {
	publisher MetricsPublisher

	mu      sync.Mutex
	gauge   GaugeMetrics
	counter CounterMetrics
}

func (m *metrics) collect(gauge GaugeMetrics) {
	m.mu.Lock()
	m.counter["PollCount"]++
	m.gauge = gauge
	m.mu.Unlock()
}

func (m *metrics) publish() error {
	m.mu.Lock()
	counter := m.counter
	gauge := m.gauge
	m.counter = make(CounterMetrics)

	m.mu.Unlock()

	counterErr := m.publisher.PublishCounter(counter)

	if counterErr != nil {
		m.mu.Lock()
		for key, val := range counter {
			m.counter[key] += val
		}
		m.mu.Unlock()
	}

	gaugeErr := m.publisher.PublishGauge(gauge)

	return errors.Join(counterErr, gaugeErr)
}
