package observability

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

func TestBrokerHandlerProducesLogTraceAndMetrics(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	runtime, err := New(config.Config{ServiceName: "checkoutd", Environment: "test"}, WithLogWriter(&logs))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer runtime.Close()

	handler := runtime.BrokerHandler("SendNotification", func(ctx context.Context, message BrokerMessage) error {
		ctx = WithFields(ctx, Fields{OrderID: "ord-5", SagaID: "saga-5", EventType: message.EventType, State: "completed"})
		runtime.RecordStepResult("SendNotification", "completed")
		runtime.LogEvent(ctx, InfoLevel, "notification delivered", Fields{})
		return nil
	})

	err = handler(context.Background(), BrokerMessage{EventType: "order.confirmed", Headers: map[string]string{}})
	if err != nil {
		t.Fatalf("handler error = %v", err)
	}
	if got := testutil.ToFloat64(runtime.Metrics.BrokerEvents.WithLabelValues("SendNotification", "order.confirmed", "completed")); got != 1 {
		t.Fatalf("broker event metric = %v, want 1", got)
	}
	for _, want := range []string{"\"step_name\":\"SendNotification\"", "\"event_type\":\"order.confirmed\"", "\"order_id\":\"ord-5\"", "\"saga_id\":\"saga-5\"", "\"trace_id\""} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("log output missing %q in %s", want, logs.String())
		}
	}
	spans := runtime.SpanRecorder.Ended()
	if len(spans) == 0 || spans[0].Name() != "SendNotification" {
		t.Fatalf("ended spans = %v, want SendNotification span", spans)
	}
}
