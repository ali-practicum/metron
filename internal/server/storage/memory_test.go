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
			m.AddCounter("PollCount", 1)
		}
	})
	wg.Go(func() {
		for range 100 {
			m.AddCounter("PollCount", 1)
		}
	})

	wg.Wait()

	val, ok, err := m.GetCounter("PollCount")

	require.NoError(t, err)
	require.Equal(t, true, ok)
	assert.Equal(t, int64(200), val)
}
