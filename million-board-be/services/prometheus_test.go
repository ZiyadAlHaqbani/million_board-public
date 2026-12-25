package services

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestUnknownPathsShareOneSeries(t *testing.T) {
	handler := PROM.Middleware(http.NotFoundHandler())
	for i := range 100 {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(fmt.Sprintf("M%d", i), fmt.Sprintf("/path%d", i), nil))
	}
	series := make(chan prometheus.Metric, 1000)
	PROM.EndpointRequests.Collect(series)
	if len(series) != 1 {
		t.Errorf("got %d series, want 1", len(series))
	}
}
