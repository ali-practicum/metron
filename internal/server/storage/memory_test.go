package storage_test

import (
	"sync"
	"testing"

	"github.com/ali-practicum/metron/internal/server/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConcurrentCounterUpdates(t *testing.T) {
	var wg sync.WaitGroup
	m := storage.NewMemoryStorage()

	wg.Go(func() {
		for range 100 {
			_, err := m.AddCounter("PollCount", 1)
			assert.NoError(t, err)
		}
	})
	wg.Go(func() {
		for range 100 {
			_, err := m.AddCounter("PollCount", 1)
			assert.NoError(t, err)
		}
	})

	wg.Wait()

	val, ok, err := m.GetCounter("PollCount")

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, int64(200), val)
}

func TestConcurrentCounterReadWrite(t *testing.T) {
	var wg sync.WaitGroup
	m := storage.NewMemoryStorage()

	// Ensure the metric exists before starting concurrent operations.
	_, err := m.AddCounter("PollCount", 0)
	require.NoError(t, err)

	wg.Go(func() {
		for range 100 {
			_, err := m.AddCounter("PollCount", 1)
			assert.NoError(t, err)
		}
	})

	wg.Go(func() {
		for range 100 {
			val, ok, err := m.GetCounter("PollCount")
			assert.NoError(t, err)
			assert.True(t, ok)
			assert.GreaterOrEqual(t, val, int64(0))
			assert.LessOrEqual(t, val, int64(100))
		}
	})

	wg.Go(func() {
		for range 100 {
			counters, err := m.GetAllCounters()
			assert.NoError(t, err)
			assert.Len(t, counters, 1)
			assert.Contains(t, counters, "PollCount")
			assert.GreaterOrEqual(t, counters["PollCount"], int64(0))
			assert.LessOrEqual(t, counters["PollCount"], int64(100))
		}
	})

	wg.Wait()

	val, ok, err := m.GetCounter("PollCount")

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, int64(100), val)
}

func TestConcurrentGaugeReadWrite(t *testing.T) {
	var wg sync.WaitGroup
	m := storage.NewMemoryStorage()

	// Ensure the metric exists before starting concurrent operations.
	err := m.SetGauge("RandomValue", 0)
	require.NoError(t, err)

	wg.Go(func() {
		for i := range 100 {
			err := m.SetGauge("RandomValue", float64(i+1))
			assert.NoError(t, err)
		}
	})

	wg.Go(func() {
		for range 100 {
			val, ok, err := m.GetGauge("RandomValue")
			assert.NoError(t, err)
			assert.True(t, ok)

			assert.GreaterOrEqual(t, val, float64(0))
			assert.LessOrEqual(t, val, float64(100))
		}
	})

	wg.Go(func() {
		for range 100 {
			gauges, err := m.GetAllGauges()
			assert.NoError(t, err)

			assert.Len(t, gauges, 1)
			assert.Contains(t, gauges, "RandomValue")
			assert.GreaterOrEqual(t, gauges["RandomValue"], float64(0))
			assert.LessOrEqual(t, gauges["RandomValue"], float64(100))
		}
	})

	wg.Wait()

	val, ok, err := m.GetGauge("RandomValue")

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, float64(100), val)
}
