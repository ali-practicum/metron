package service

import (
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

type Service struct {
	storage Storage
}

func New(storage Storage) *Service {
	return &Service{storage: storage}
}

func (m *Service) Update(metric MetricUpdate) error {
	if metric.Value == "" {
		return ErrEmptyValue
	}
	switch metric.Type {
	case Counter:
		val, err := strconv.ParseInt(metric.Value, 10, 64)
		if err != nil {
			return fmt.Errorf("%w (%s): %w", ErrInvalidValue, metric.Type, err)
		}
		_, err = m.storage.AddCounter(metric.Name, val)
		return err
	case Gauge:
		val, err := strconv.ParseFloat(metric.Value, 64)
		if err != nil {
			return fmt.Errorf("%w (%s): %w", ErrInvalidValue, metric.Type, err)
		}
		return m.storage.SetGauge(metric.Name, val)
	default:
		return ErrInvalidMetricType
	}
}
