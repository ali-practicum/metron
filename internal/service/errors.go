package service

import "errors"

var (
	ErrMetricNotFound    = errors.New("metric not found")
	ErrInvalidMetricType = errors.New("invalid metric type")
	ErrInvalidValue      = errors.New("invalid value for a metric type")
	ErrEmptyValue        = errors.New("metric value is empty")
)
