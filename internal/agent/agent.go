package agent

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"
)

type Agent struct {
	pollInterval, reportInterval time.Duration
	log                          *slog.Logger
	metrics                      *metrics
}

func New(
	pollInterval, reportInterval time.Duration,
	log *slog.Logger,
	publisher MetricsPublisher,
) (*Agent, error) {
	if publisher == nil {
		return nil, errors.New("nil Publisher")
	}
	if log == nil {
		return nil, errors.New("nil Logger")
	}

	if pollInterval <= 0 {
		return nil, errors.New("pollInterval must be a positive value")
	}

	if reportInterval <= 0 {
		return nil, errors.New("reportInterval must be a positive value")
	}

	return &Agent{
		pollInterval:   pollInterval,
		reportInterval: reportInterval,
		log:            log,
		metrics: &metrics{
			publisher: publisher,
			counters:  make(CounterMetrics),
		},
	}, nil
}

func (a *Agent) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() {
		var m runtime.MemStats
		ticker := time.NewTicker(a.pollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runtime.ReadMemStats(&m)
				gauges := makeGaugeMetrics(&m)
				a.metrics.collect(gauges)
			}
		}
	})

	wg.Go(func() {
		ticker := time.NewTicker(a.reportInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := a.metrics.publish(ctx); err != nil {
					a.log.Error("failed to publish metrics", "error", err)
				}
			}
		}
	})

	// NOTE: Pending metrics may be lost on shutdown.
	// Consider flushing them before the agent terminates.
	wg.Wait()
}

func makeGaugeMetrics(m *runtime.MemStats) GaugeMetrics {
	gauges := make(GaugeMetrics)
	gauges["RandomValue"] = rand.Float64()
	gauges["Alloc"] = float64(m.Alloc)
	gauges["BuckHashSys"] = float64(m.BuckHashSys)
	gauges["Frees"] = float64(m.Frees)
	gauges["GCCPUFraction"] = float64(m.GCCPUFraction)
	gauges["GCSys"] = float64(m.GCSys)
	gauges["HeapAlloc"] = float64(m.HeapAlloc)
	gauges["HeapIdle"] = float64(m.HeapIdle)
	gauges["HeapInuse"] = float64(m.HeapInuse)
	gauges["HeapObjects"] = float64(m.HeapObjects)
	gauges["HeapReleased"] = float64(m.HeapReleased)
	gauges["HeapSys"] = float64(m.HeapSys)
	gauges["LastGC"] = float64(m.LastGC)
	gauges["Lookups"] = float64(m.Lookups)
	gauges["MCacheInuse"] = float64(m.MCacheInuse)
	gauges["MCacheSys"] = float64(m.MCacheSys)
	gauges["MSpanInuse"] = float64(m.MSpanInuse)
	gauges["MSpanSys"] = float64(m.MSpanSys)
	gauges["Mallocs"] = float64(m.Mallocs)
	gauges["NextGC"] = float64(m.NextGC)
	gauges["NumForcedGC"] = float64(m.NumForcedGC)
	gauges["NumGC"] = float64(m.NumGC)
	gauges["OtherSys"] = float64(m.OtherSys)
	gauges["PauseTotalNs"] = float64(m.PauseTotalNs)
	gauges["StackInuse"] = float64(m.StackInuse)
	gauges["StackSys"] = float64(m.StackSys)
	gauges["Sys"] = float64(m.Sys)
	gauges["TotalAlloc"] = float64(m.TotalAlloc)
	return gauges
}
