package service

import (
	"errors"
	"fmt"
)

var (
	ErrValidation     = errors.New("validation error")
	ErrMetricNotFound = errors.New("metric not found")

	ErrInvalidMetricType = fmt.Errorf("%w: invalid metric type", ErrValidation)
	ErrInvalidValue      = fmt.Errorf("%w: invalid value for a metric type", ErrValidation)
	ErrEmptyValue        = fmt.Errorf("%w: metric value is empty", ErrValidation)
	ErrEmptyName         = fmt.Errorf("%w: metric name is empty", ErrValidation)
)
