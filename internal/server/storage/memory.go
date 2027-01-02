package storage

import (
	"maps"
	"sync"

	"github.com/ali-practicum/metron/internal/server/service"
)

type memoryStorage struct {
	mu       sync.RWMutex
	gauges   map[string]float64
	counters map[string]int64
}

var _ service.Storage = (*memoryStorage)(nil)

func NewMemoryStorage() *memoryStorage {
	return &memoryStorage{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}

func (m *memoryStorage) SetGauge(key string, value float64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gauges[key] = value
	return nil
}

func (m *memoryStorage) GetGauge(key string) (float64, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	val, ok := m.gauges[key]
	return val, ok, nil
}

func (m *memoryStorage) AddCounter(key string, value int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counters[key] += value
	return m.counters[key], nil
}

func (m *memoryStorage) GetCounter(key string) (int64, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	val, ok := m.counters[key]

	return val, ok, nil
}

func (m *memoryStorage) GetAllCounters() (map[string]int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return maps.Clone(m.counters), nil
}

func (m *memoryStorage) GetAllGauges() (map[string]float64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return maps.Clone(m.gauges), nil
}
