package publisher

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/ali-practicum/metron/internal/agent"
)

type httpPublisher struct {
	hostname string
}

func NewHTTPPublisher(hostname string) *httpPublisher {
	return &httpPublisher{hostname: hostname}
}

func (h *httpPublisher) updateMetric(metricType, metricName, metricValue string) error {
	url := fmt.Sprintf("http://%s/update/%s/%s/%s", h.hostname, metricType, metricName, metricValue)
	resp, err := http.Post(url, "text/plain", nil)

	if err != nil {
		return fmt.Errorf("%w (%s/%s/%s): %w", agent.ErrMetricPublishFailed, metricType, metricName, metricValue, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w (%s/%s/%s): %d", agent.ErrMetricPublishFailed, metricType, metricName, metricValue, resp.StatusCode)
	}
	return nil
}

func (h *httpPublisher) PublishGauges(gauges agent.GaugeMetrics) error {
	for k, v := range gauges {
		val := strconv.FormatFloat(v, 'f', -1, 64)
		err := h.updateMetric("gauge", k, val)

		if err != nil {
			return err
		}
	}

	return nil
}

func (h *httpPublisher) PublishCounters(counters agent.CounterMetrics) error {
	for k, v := range counters {
		val := strconv.FormatInt(v, 10)
		err := h.updateMetric("counter", k, val)

		if err != nil {
			return err
		}
	}

	return nil
}
