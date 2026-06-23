package observability

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/logging"
	platformmetrics "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/metrics"
	platformtracing "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/tracing"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	grpcpkg "google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type contextKey string

const fieldsContextKey contextKey = "observability-fields"

type Level string

const (
	InfoLevel  Level = "info"
	ErrorLevel Level = "error"
)

type Fields struct {
	TraceID        string
	OrderID        string
	SagaID         string
	StepName       string
	State          string
	EventType      string
	IdempotencyKey string
}

type BrokerMessage struct {
	EventType string
	Headers   map[string]string
}

type BrokerHandler func(context.Context, BrokerMessage) error

type Option func(*options)

type options struct {
	logWriter io.Writer
}

type Runtime struct {
	Logger         zerolog.Logger
	Metrics        platformmetrics.Collector
	Registry       *prometheus.Registry
	TracerProvider *tracesdk.TracerProvider
	Tracer         trace.Tracer
	Propagator     propagation.TextMapPropagator
	SpanRecorder   *tracetest.SpanRecorder

	closeOnce sync.Once
	closeErr  error
}

func WithLogWriter(writer io.Writer) Option {
	return func(opts *options) {
		opts.logWriter = writer
	}
}

func New(cfg config.Config, opts ...Option) (*Runtime, error) {
	settings := options{}
	for _, opt := range opts {
		opt(&settings)
	}

	logger := logging.New(cfg)
	if settings.logWriter != nil {
		logger = logging.NewWithWriter(cfg, zerolog.MultiLevelWriter(settings.logWriter))
	}

	metrics := platformmetrics.New(cfg)
	tracing, err := platformtracing.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("build tracing provider: %w", err)
	}

	return &Runtime{
		Logger:         logger,
		Metrics:        metrics,
		Registry:       metrics.Registry,
		TracerProvider: tracing.TracerProvider,
		Tracer:         tracing.TracerProvider.Tracer(cfg.ServiceName),
		Propagator:     tracing.Propagator,
		SpanRecorder:   tracing.SpanRecorder,
	}, nil
}

func (r *Runtime) Close() error {
	r.closeOnce.Do(func() {
		if r.TracerProvider != nil {
			r.closeErr = r.TracerProvider.Shutdown(context.Background())
		}
	})
	return r.closeErr
}

func (r *Runtime) MetricsHandler() http.Handler {
	return promhttp.HandlerFor(r.Registry, promhttp.HandlerOpts{})
}

func WithFields(ctx context.Context, fields Fields) context.Context {
	merged := mergeFields(CurrentFields(ctx), fields)
	return context.WithValue(ctx, fieldsContextKey, merged)
}

func CurrentFields(ctx context.Context) Fields {
	fields, _ := ctx.Value(fieldsContextKey).(Fields)
	if fields.TraceID == "" {
		fields.TraceID = TraceIDFromContext(ctx)
	}
	return fields
}

func TraceIDFromContext(ctx context.Context) string {
	spanContext := trace.SpanContextFromContext(ctx)
	if !spanContext.IsValid() {
		return ""
	}
	return spanContext.TraceID().String()
}

func (r *Runtime) StartStep(ctx context.Context, stepName string, fields Fields, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	fields.StepName = canonicalStepName(stepName)
	ctx, span := r.Tracer.Start(ctx, fields.StepName, trace.WithAttributes(append(attributesFromFields(fields), attrs...)...))
	fields.TraceID = TraceIDFromContext(ctx)
	ctx = WithFields(ctx, fields)
	return ctx, span
}

func (r *Runtime) LogEvent(ctx context.Context, level Level, message string, fields Fields) {
	merged := mergeFields(CurrentFields(ctx), fields)
	if merged.TraceID == "" {
		merged.TraceID = TraceIDFromContext(ctx)
	}
	logger := r.Logger.With().Logger()
	if merged.TraceID != "" {
		logger = logger.With().Str("trace_id", merged.TraceID).Logger()
	}
	if merged.OrderID != "" {
		logger = logger.With().Str("order_id", merged.OrderID).Logger()
	}
	if merged.SagaID != "" {
		logger = logger.With().Str("saga_id", merged.SagaID).Logger()
	}
	if merged.StepName != "" {
		logger = logger.With().Str("step_name", merged.StepName).Logger()
	}
	if merged.State != "" {
		logger = logger.With().Str("state", merged.State).Logger()
	}
	if merged.EventType != "" {
		logger = logger.With().Str("event_type", merged.EventType).Logger()
	}
	if merged.IdempotencyKey != "" {
		logger = logger.With().Str("idempotency_key", merged.IdempotencyKey).Logger()
	}

	switch level {
	case ErrorLevel:
		logger.Error().Msg(message)
	default:
		logger.Info().Msg(message)
	}
}

func (r *Runtime) RecordOrderState(state string) {
	r.Metrics.OrderStates.WithLabelValues(state).Inc()
}

func (r *Runtime) RecordStepResult(stepName string, state string) {
	r.Metrics.StepResults.WithLabelValues(canonicalStepName(stepName), state).Inc()
}

func (r *Runtime) HTTPMiddleware(stepName string) func(http.Handler) http.Handler {
	canonical := canonicalStepName(stepName)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := r.Propagator.Extract(req.Context(), propagation.HeaderCarrier(req.Header))
			ctx, span := r.StartStep(ctx, canonical, Fields{StepName: canonical})
			defer span.End()

			writer := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(writer, req.WithContext(ctx))
			r.Metrics.HTTPRequests.WithLabelValues(req.Method, req.URL.Path, strconv.Itoa(writer.statusCode)).Inc()
		})
	}
}

func (r *Runtime) GRPCUnaryServerInterceptor(stepName string) grpcpkg.UnaryServerInterceptor {
	canonical := canonicalStepName(stepName)
	return func(ctx context.Context, req any, info *grpcpkg.UnaryServerInfo, handler grpcpkg.UnaryHandler) (any, error) {
		ctx, span := r.StartStep(ctx, canonical, Fields{StepName: canonical})
		defer span.End()

		resp, err := handler(ctx, req)
		grpcStatus := status.Code(err).String()
		r.Metrics.GRPCRequests.WithLabelValues(canonical, grpcStatus).Inc()
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		_ = info
		return resp, err
	}
}

func (r *Runtime) BrokerHandler(stepName string, next BrokerHandler) BrokerHandler {
	canonical := canonicalStepName(stepName)
	return func(ctx context.Context, message BrokerMessage) error {
		ctx = r.Propagator.Extract(ctx, propagation.MapCarrier(message.Headers))
		ctx, span := r.StartStep(ctx, canonical, Fields{StepName: canonical, EventType: message.EventType})
		defer span.End()

		err := next(ctx, message)
		state := "completed"
		if err != nil {
			state = "failed"
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		r.Metrics.BrokerEvents.WithLabelValues(canonical, message.EventType, state).Inc()
		return err
	}
}

func FindAttr(attrs []attribute.KeyValue, key string) string {
	for _, attr := range attrs {
		if string(attr.Key) == key {
			return attr.Value.AsString()
		}
	}
	return ""
}

func canonicalStepName(stepName string) string {
	switch stepName {
	case "StartOrderPaymentSaga":
		return "StartSaga"
	case "SendOrderConfirmedNotification":
		return "SendNotification"
	default:
		return stepName
	}
}

func attributesFromFields(fields Fields) []attribute.KeyValue {
	attrs := make([]attribute.KeyValue, 0, 6)
	if fields.OrderID != "" {
		attrs = append(attrs, attribute.String("order.id", fields.OrderID))
	}
	if fields.SagaID != "" {
		attrs = append(attrs, attribute.String("saga.id", fields.SagaID))
	}
	if fields.StepName != "" {
		attrs = append(attrs, attribute.String("step.name", fields.StepName))
	}
	if fields.State != "" {
		attrs = append(attrs, attribute.String("step.state", fields.State))
	}
	if fields.EventType != "" {
		attrs = append(attrs, attribute.String("event.type", fields.EventType))
	}
	if fields.IdempotencyKey != "" {
		attrs = append(attrs, attribute.String("idempotency.key", fields.IdempotencyKey))
	}
	return attrs
}

func mergeFields(base Fields, next Fields) Fields {
	if next.TraceID != "" {
		base.TraceID = next.TraceID
	}
	if next.OrderID != "" {
		base.OrderID = next.OrderID
	}
	if next.SagaID != "" {
		base.SagaID = next.SagaID
	}
	if next.StepName != "" {
		base.StepName = canonicalStepName(next.StepName)
	}
	if next.State != "" {
		base.State = next.State
	}
	if next.EventType != "" {
		base.EventType = next.EventType
	}
	if next.IdempotencyKey != "" {
		base.IdempotencyKey = next.IdempotencyKey
	}
	return base
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}
