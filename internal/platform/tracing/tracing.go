package tracing

import (
	"context"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

type Provider struct {
	TracerProvider *tracesdk.TracerProvider
	Propagator     propagation.TextMapPropagator
	SpanRecorder   *tracetest.SpanRecorder
}

func New(cfg config.Config) (Provider, error) {
	ctx := context.Background()
	spanRecorder := tracetest.NewSpanRecorder()
	resource, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			attribute.String("deployment.environment", cfg.Environment),
		),
	)
	if err != nil {
		return Provider{}, err
	}

	options := []tracesdk.TracerProviderOption{
		tracesdk.WithResource(resource),
		tracesdk.WithSpanProcessor(spanRecorder),
	}

	if cfg.OTLPEndpoint != "" {
		exporterOptions := []otlptracehttp.Option{}
		if cfg.OTLPInsecure {
			exporterOptions = append(exporterOptions, otlptracehttp.WithInsecure())
		}
		exporterOptions = append(exporterOptions, otlptracehttp.WithEndpoint(cfg.OTLPEndpoint))
		exporter, err := otlptracehttp.New(ctx, exporterOptions...)
		if err != nil {
			return Provider{}, err
		}
		options = append(options, tracesdk.WithBatcher(exporter))
	}

	tracerProvider := tracesdk.NewTracerProvider(options...)
	propagator := propagation.TraceContext{}
	otel.SetTracerProvider(tracerProvider)
	otel.SetTextMapPropagator(propagator)

	return Provider{TracerProvider: tracerProvider, Propagator: propagator, SpanRecorder: spanRecorder}, nil
}
