package publisher

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/ali-practicum/metron/internal/agent"
)

type httpPublisher struct {
	baseURL string
	client  *http.Client
}

var _ agent.MetricsPublisher = (*httpPublisher)(nil)

func NewHTTPPublisher(hostname string) *httpPublisher {
	return &httpPublisher{
		baseURL: hostname,
		client: &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (h *httpPublisher) updateMetric(metricType, metricName, metricValue string) error {

	endpoint, err := url.JoinPath(
		h.baseURL,
		"update",
		metricType,
		metricName,
		metricValue,
	)

	if err != nil {
		return fmt.Errorf("%w: %s: %w", agent.ErrMetricPublishFailed, endpoint, err)
	}

	resp, err := h.client.Post(endpoint, "text/plain", nil)

	if err != nil {
		return fmt.Errorf("%w: %s: %w", agent.ErrMetricPublishFailed, endpoint, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w: %s: unexpected status code %d",
			agent.ErrMetricPublishFailed, endpoint, resp.StatusCode)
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
