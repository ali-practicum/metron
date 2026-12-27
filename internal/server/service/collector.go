package service

import (
	"errors"
	"fmt"
	"strconv"
)

type MetricType string

const (
	Counter MetricType = "counter"
	Gauge   MetricType = "gauge"
)

type MetricUpdate struct {
	Type  MetricType
	Name  string
	Value string
}

type MetricGet struct {
	Type MetricType
	Name string
}

type MetricValue struct {
	Type  MetricType
	Value string
	Name  string
}

type Collector struct {
	storage Storage
}

func NewCollector(storage Storage) (*Collector, error) {
	if storage == nil {
		return nil, errors.New("nil Storage")
	}
	return &Collector{storage: storage}, nil
}

func (c *Collector) Get(metric MetricGet) (string, error) {
	if metric.Name == "" {
		return "", ErrEmptyName
	}
	switch metric.Type {
	case Counter:
		val, ok, err := c.storage.GetCounter(metric.Name)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrMetricNotFound
		}
		return strconv.FormatInt(val, 10), nil
	case Gauge:
		val, ok, err := c.storage.GetGauge(metric.Name)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrMetricNotFound
		}
		return strconv.FormatFloat(val, 'f', -1, 64), nil
	default:
		return "", ErrInvalidMetricType
	}
}

func (c *Collector) GetAll() ([]MetricValue, error) {
	counters, err := c.storage.GetAllCounters()

	if err != nil {
		return nil, err
	}

	gauges, err := c.storage.GetAllGauges()

	if err != nil {
		return nil, err
	}

	m := make([]MetricValue, 0, len(counters)+len(gauges))

	for k, v := range counters {
		val := strconv.FormatInt(v, 10)
		m = append(m, MetricValue{
			Type:  "counter",
			Value: val,
			Name:  k,
		})
	}

	for k, v := range gauges {
		val := strconv.FormatFloat(v, 'f', -1, 64)
		m = append(m, MetricValue{
			Type:  "gauge",
			Value: val,
			Name:  k,
		})
	}
	return m, nil
}

func (c *Collector) Update(metric MetricUpdate) error {
	if metric.Value == "" {
		return ErrEmptyValue
	}
	if metric.Name == "" {
		return ErrEmptyName
	}

	switch metric.Type {
	case Counter:
		val, err := strconv.ParseInt(metric.Value, 10, 64)
		if err != nil {
			return fmt.Errorf("%w (%s): %w", ErrInvalidValue, metric.Type, err)
		}
		_, err = c.storage.AddCounter(metric.Name, val)
		return err
	case Gauge:
		val, err := strconv.ParseFloat(metric.Value, 64)
		if err != nil {
			return fmt.Errorf("%w (%s): %w", ErrInvalidValue, metric.Type, err)
		}
		return c.storage.SetGauge(metric.Name, val)
	default:
		return ErrInvalidMetricType
	}
}
