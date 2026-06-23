package observability

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

func TestHTTPMiddlewareProducesLogTraceAndMetrics(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	runtime, err := New(config.Config{ServiceName: "checkoutd", Environment: "test"}, WithLogWriter(&logs))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer runtime.Close()

	handler := runtime.HTTPMiddleware("CreateOrder")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := WithFields(r.Context(), Fields{OrderID: "ord-3", SagaID: "saga-3", State: "completed", EventType: "command"})
		runtime.RecordStepResult("CreateOrder", "completed")
		runtime.LogEvent(ctx, InfoLevel, "order created", Fields{})
		w.WriteHeader(http.StatusCreated)
	}))

	req := httptest.NewRequest(http.MethodPost, "/orders", nil)
	req.Header.Set("X-Request-Id", "req-1")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusCreated)
	}
	if got := testutil.ToFloat64(runtime.Metrics.HTTPRequests.WithLabelValues(http.MethodPost, "/orders", "201")); got != 1 {
		t.Fatalf("http request metric = %v, want 1", got)
	}
	for _, want := range []string{"\"step_name\":\"CreateOrder\"", "\"order_id\":\"ord-3\"", "\"saga_id\":\"saga-3\"", "\"trace_id\""} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("log output missing %q in %s", want, logs.String())
		}
	}
	spans := runtime.SpanRecorder.Ended()
	if len(spans) == 0 || spans[0].Name() != "CreateOrder" {
		t.Fatalf("ended spans = %v, want CreateOrder span", spans)
	}
}
