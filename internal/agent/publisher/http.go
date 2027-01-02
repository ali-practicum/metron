package publisher

import (
	"context"
	"errors"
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

func (h *httpPublisher) updateMetric(ctx context.Context, metricType, metricName, metricValue string) error {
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

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		nil,
	)

	if err != nil {
		return fmt.Errorf("%w: %s: %w", agent.ErrMetricPublishFailed, endpoint, err)
	}
	req.Header.Set("Content-Type", "text/plain")

	resp, err := h.client.Do(req)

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

func (h *httpPublisher) PublishGauges(ctx context.Context, gauges agent.GaugeMetrics) error {
	for k, v := range gauges {
		val := strconv.FormatFloat(v, 'f', -1, 64)
		err := h.updateMetric(ctx, "gauge", k, val)

		if err != nil {
			return err
		}
	}

	return nil
}

func (h *httpPublisher) PublishCounters(ctx context.Context, counters agent.CounterMetrics) (agent.CounterMetrics, error) {
	remaining := make(agent.CounterMetrics)
	var counterErr error

	for k, v := range counters {
		val := strconv.FormatInt(v, 10)
		err := h.updateMetric(ctx, "counter", k, val)

		if err != nil {
			remaining[k] = v
			counterErr = errors.Join(counterErr, err)
		}
	}

	return remaining, counterErr
}
