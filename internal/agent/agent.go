package agent

import (
	"errors"
	"log/slog"
	"runtime"
	"sync"
	"time"
)

type Publisher interface {
	PublishGauge(gauge GaugeMetrics) error
	PublishCounter(counter CounterMetrics) error
}

type agent struct {
	pollInterval   time.Duration
	reportInterval time.Duration

	publisher Publisher

	mu      sync.Mutex
	gauge   GaugeMetrics
	counter CounterMetrics

	log *slog.Logger
}

func New(pollInterval, reportInterval time.Duration, log *slog.Logger, publisher Publisher) *agent {
	if publisher == nil {
		panic("nil Publisher")
	}

	if log == nil {
		panic("nil Logger")
	}

	if pollInterval <= 0 {
		panic("pollInterval must be a positive value")
	}

	if reportInterval <= 0 {
		panic("reportInterval must be a positive value")
	}

	return &agent{
		pollInterval:   pollInterval,
		reportInterval: reportInterval,
		publisher:      publisher,
		log:            log,
		counter:        make(CounterMetrics),
	}
}

func (a *agent) Run() {
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			time.Sleep(a.pollInterval)
			a.collect()
		}
	})

	wg.Go(func() {
		for {
			time.Sleep(a.reportInterval)
			if err := a.publish(); err != nil {
				a.log.Error("failed to publish metrics", "error", err)
			}
		}
	})

	wg.Wait()
}

func (a *agent) collect() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	gauge := makeGaugeMetrics(&m)

	a.mu.Lock()
	a.counter["PollCount"]++
	a.gauge = gauge
	a.mu.Unlock()
}

func (a *agent) publish() error {
	a.mu.Lock()
	counter := a.counter
	gauge := a.gauge
	a.counter = make(CounterMetrics)

	a.mu.Unlock()

	counterErr := a.publisher.PublishCounter(counter)

	if counterErr != nil {
		a.mu.Lock()
		for key, val := range counter {
			a.counter[key] += val
		}
		a.mu.Unlock()
	}

	gaugeErr := a.publisher.PublishGauge(gauge)

	return errors.Join(counterErr, gaugeErr)
}
