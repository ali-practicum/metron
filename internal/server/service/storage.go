package service

type GaugeStorage interface {
	SetGauge(key string, value float64) error
	GetGauge(key string) (float64, bool, error)
	GetAllGauges() (map[string]float64, error)
}

type CounterStorage interface {
	AddCounter(key string, value int64) (int64, error)
	GetCounter(key string) (int64, bool, error)
	GetAllCounters() (map[string]int64, error)
}

type Storage interface {
	GaugeStorage
	CounterStorage
}
