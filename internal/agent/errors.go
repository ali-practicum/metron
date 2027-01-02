package agent

import (
	"errors"
)

var ErrMetricPublishFailed = errors.New("failed to publish metric")
