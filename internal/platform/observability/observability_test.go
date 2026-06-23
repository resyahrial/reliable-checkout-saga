package observability

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"go.opentelemetry.io/otel/attribute"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
)

func TestNewBuildsCentralizedRuntime(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	runtime, err := New(config.Config{ServiceName: "checkoutd", Environment: "test"}, WithLogWriter(&logs))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer runtime.Close()

	if runtime.Logger.GetLevel().String() == "" {
		t.Fatal("logger level should be configured")
	}

	ctx, span := runtime.StartStep(context.Background(), "CreateOrder", Fields{OrderID: "ord-1", SagaID: "saga-1", IdempotencyKey: "idem-1"})
	runtime.LogEvent(ctx, InfoLevel, "step finished", Fields{
		OrderID:        "ord-1",
		SagaID:         "saga-1",
		StepName:       "CreateOrder",
		State:          "completed",
		EventType:      "command",
		IdempotencyKey: "idem-1",
	})
	span.End()

	gotLog := logs.String()
	for _, want := range []string{"\"trace_id\"", "\"order_id\":\"ord-1\"", "\"saga_id\":\"saga-1\"", "\"step_name\":\"CreateOrder\"", "\"state\":\"completed\"", "\"event_type\":\"command\"", "\"idempotency_key\":\"idem-1\""} {
		if !strings.Contains(gotLog, want) {
			t.Fatalf("log output missing %q in %s", want, gotLog)
		}
	}

	runtime.RecordStepResult("CreateOrder", "completed")
	runtime.RecordOrderState("created")

	if got := testutil.CollectAndCount(runtime.Metrics.StepResults); got != 1 {
		t.Fatalf("step metric count = %d, want 1", got)
	}

	if got := testutil.CollectAndCount(runtime.Metrics.OrderStates); got != 1 {
		t.Fatalf("order metric count = %d, want 1", got)
	}
	if got := testutil.ToFloat64(runtime.Metrics.StepResults.WithLabelValues("CreateOrder", "completed")); got != 1 {
		t.Fatalf("step metric value = %v, want 1", got)
	}
	if got := testutil.ToFloat64(runtime.Metrics.OrderStates.WithLabelValues("created")); got != 1 {
		t.Fatalf("order metric value = %v, want 1", got)
	}

	ctx, span = runtime.StartStep(context.Background(), "CreateOrder", Fields{OrderID: "ord-1"}, attribute.String("custom", "value"))
	span.End()

	spans := runtime.SpanRecorder.Ended()
	if len(spans) == 0 {
		t.Fatal("expected at least one ended span")
	}
	spanSnapshot := spans[len(spans)-1]
	if spanSnapshot.Name() != "CreateOrder" {
		t.Fatalf("span name = %q, want %q", spanSnapshot.Name(), "CreateOrder")
	}
	if got := FindAttr(spanSnapshot.Attributes(), "order.id"); got != "ord-1" {
		t.Fatalf("span order.id = %q, want %q", got, "ord-1")
	}
	if got := FindAttr(spanSnapshot.Attributes(), "custom"); got != "value" {
		t.Fatalf("span custom attr = %q, want %q", got, "value")
	}
	if traceID := TraceIDFromContext(ctx); traceID == "" {
		t.Fatal("trace id should be attached to context")
	}
	if !strings.Contains(logs.String(), "\"service\":\"checkoutd\"") {
		t.Fatalf("log output missing service field: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "\"env\":\"test\"") {
		t.Fatalf("log output missing env field: %s", logs.String())
	}

	if err := runtime.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := runtime.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
}

func TestWithFieldsAddsTraceAwareLoggerContext(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	runtime, err := New(config.Config{ServiceName: "checkoutd", Environment: "test"}, WithLogWriter(&logs))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer runtime.Close()

	ctx, span := runtime.StartStep(context.Background(), "ReserveInventory", Fields{OrderID: "ord-2", SagaID: "saga-2"})
	defer span.End()

	ctx = WithFields(ctx, Fields{StepName: "ReserveInventory", State: "started", EventType: "event"})
	runtime.LogEvent(ctx, InfoLevel, "inventory step started", Fields{})

	gotLog := logs.String()
	for _, want := range []string{"\"trace_id\"", "\"order_id\":\"ord-2\"", "\"saga_id\":\"saga-2\"", "\"step_name\":\"ReserveInventory\"", "\"state\":\"started\"", "\"event_type\":\"event\""} {
		if !strings.Contains(gotLog, want) {
			t.Fatalf("log output missing %q in %s", want, gotLog)
		}
	}
	if strings.Contains(gotLog, "idempotency_key") {
		t.Fatalf("unexpected idempotency_key in log output: %s", gotLog)
	}
	if got := CurrentFields(ctx); got.OrderID != "ord-2" || got.SagaID != "saga-2" || got.StepName != "ReserveInventory" {
		t.Fatalf("CurrentFields() = %+v", got)
	}
	if TraceIDFromContext(ctx) == "" {
		t.Fatal("TraceIDFromContext() should return a trace id")
	}
}

func containsSpanNamed(spans []tracesdk.ReadOnlySpan, name string) bool {
	for _, span := range spans {
		if span.Name() == name {
			return true
		}
	}
	return false
}
