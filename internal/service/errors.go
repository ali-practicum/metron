package service

import "errors"

var ErrMetricNotFound = errors.New("metric not found")
var ErrInvalidMetricType = errors.New("invalid metric type")
var ErrInvalidValue = errors.New("invalid value for a metric type")
var ErrEmptyValue = errors.New("metric value is empty")
