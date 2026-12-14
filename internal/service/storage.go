package service

import "context"

type GaugeStorage interface {
	SetGauge(ctx context.Context, key string, value float64) error
	GetGauge(ctx context.Context, key string) (float64, error)
}

type CounterStorage interface {
	AddCounter(ctx context.Context, key string, value int64) (int64, error)
	GetCounter(ctx context.Context, key string) (int64, error)
}

type Storage interface {
	GaugeStorage
	CounterStorage
}
