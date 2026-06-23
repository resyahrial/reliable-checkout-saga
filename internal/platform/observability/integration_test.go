package observability

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

func TestBusinessStepsProduceRequiredSignals(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	runtime, err := New(config.Config{ServiceName: "checkoutd", Environment: "test", OTLPEndpoint: ""}, WithLogWriter(&logs))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer runtime.Close()

	testCases := []struct {
		stepName  string
		state     string
		eventType string
	}{
		{stepName: "CreateOrder", state: "created", eventType: "command"},
		{stepName: "StartOrderPaymentSaga", state: "started", eventType: "event"},
		{stepName: "ReserveInventory", state: "reserved", eventType: "event"},
		{stepName: "AuthorizePayment", state: "authorized", eventType: "event"},
		{stepName: "CapturePayment", state: "captured", eventType: "event"},
		{stepName: "RecordLedgerEntry", state: "recorded", eventType: "event"},
		{stepName: "ConfirmOrder", state: "confirmed", eventType: "event"},
		{stepName: "SendOrderConfirmedNotification", state: "delivered", eventType: "event"},
	}

	for index, tc := range testCases {
		ctx, span := runtime.StartStep(context.Background(), tc.stepName, Fields{
			OrderID:        fmt.Sprintf("ord-%d", index),
			SagaID:         fmt.Sprintf("saga-%d", index),
			IdempotencyKey: fmt.Sprintf("idem-%d", index),
			EventType:      tc.eventType,
			State:          tc.state,
		})
		runtime.RecordStepResult(tc.stepName, tc.state)
		if tc.stepName == "CreateOrder" || tc.stepName == "ConfirmOrder" {
			runtime.RecordOrderState(tc.state)
		}
		runtime.LogEvent(ctx, InfoLevel, "business step recorded", Fields{})
		span.End()
	}

	for _, expectedStep := range []string{"CreateOrder", "StartSaga", "ReserveInventory", "AuthorizePayment", "CapturePayment", "RecordLedgerEntry", "ConfirmOrder", "SendNotification"} {
		if got := testutil.ToFloat64(runtime.Metrics.StepResults.WithLabelValues(expectedStep, expectedStateForStep(expectedStep))); got != 1 {
			t.Fatalf("step metric for %s = %v, want 1", expectedStep, got)
		}
		if !strings.Contains(logs.String(), fmt.Sprintf("\"step_name\":\"%s\"", expectedStep)) {
			t.Fatalf("missing log entry for step %s in %s", expectedStep, logs.String())
		}
	}

	spans := runtime.SpanRecorder.Ended()
	for _, expectedSpan := range []string{"CreateOrder", "StartSaga", "ReserveInventory", "AuthorizePayment", "CapturePayment", "RecordLedgerEntry", "ConfirmOrder", "SendNotification"} {
		if !containsSpanNamed(spans, expectedSpan) {
			t.Fatalf("missing span %q in %+v", expectedSpan, spans)
		}
	}
	if got := testutil.ToFloat64(runtime.Metrics.OrderStates.WithLabelValues("created")); got != 1 {
		t.Fatalf("created order state metric = %v, want 1", got)
	}
	if got := testutil.ToFloat64(runtime.Metrics.OrderStates.WithLabelValues("confirmed")); got != 1 {
		t.Fatalf("confirmed order state metric = %v, want 1", got)
	}
}

func expectedStateForStep(step string) string {
	switch step {
	case "CreateOrder":
		return "created"
	case "StartSaga":
		return "started"
	case "ReserveInventory":
		return "reserved"
	case "AuthorizePayment":
		return "authorized"
	case "CapturePayment":
		return "captured"
	case "RecordLedgerEntry":
		return "recorded"
	case "ConfirmOrder":
		return "confirmed"
	case "SendNotification":
		return "delivered"
	default:
		return ""
	}
}
