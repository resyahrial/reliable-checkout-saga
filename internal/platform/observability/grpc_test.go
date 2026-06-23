package observability

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	grpcpkg "google.golang.org/grpc"
)

func TestGRPCInterceptorProducesLogTraceAndMetrics(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	runtime, err := New(config.Config{ServiceName: "checkoutd", Environment: "test"}, WithLogWriter(&logs))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer runtime.Close()

	interceptor := runtime.GRPCUnaryServerInterceptor("AuthorizePayment")
	_, err = interceptor(context.Background(), "request", &grpcpkg.UnaryServerInfo{FullMethod: "/reliablecheckoutsaga.payment.v1.PaymentService/AuthorizePayment"}, func(ctx context.Context, req any) (any, error) {
		ctx = WithFields(ctx, Fields{OrderID: "ord-4", SagaID: "saga-4", IdempotencyKey: "idem-4", State: "completed"})
		runtime.RecordStepResult("AuthorizePayment", "completed")
		runtime.LogEvent(ctx, InfoLevel, "payment authorized", Fields{})
		return "ok", nil
	})
	if err != nil {
		t.Fatalf("interceptor error = %v", err)
	}
	if got := testutil.ToFloat64(runtime.Metrics.GRPCRequests.WithLabelValues("AuthorizePayment", "OK")); got != 1 {
		t.Fatalf("grpc request metric = %v, want 1", got)
	}
	for _, want := range []string{"\"step_name\":\"AuthorizePayment\"", "\"order_id\":\"ord-4\"", "\"saga_id\":\"saga-4\"", "\"idempotency_key\":\"idem-4\"", "\"trace_id\""} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("log output missing %q in %s", want, logs.String())
		}
	}
	spans := runtime.SpanRecorder.Ended()
	if len(spans) == 0 || spans[0].Name() != "AuthorizePayment" {
		t.Fatalf("ended spans = %v, want AuthorizePayment span", spans)
	}
}
