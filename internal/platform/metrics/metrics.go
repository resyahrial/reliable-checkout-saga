package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

type Collector struct {
	Namespace string
	Registry  *prometheus.Registry

	OrderStates  *prometheus.CounterVec
	StepResults  *prometheus.CounterVec
	HTTPRequests *prometheus.CounterVec
	GRPCRequests *prometheus.CounterVec
	BrokerEvents *prometheus.CounterVec
}

func New(cfg config.Config) Collector {
	registry := prometheus.NewRegistry()
	collector := Collector{
		Namespace: cfg.ServiceName,
		Registry:  registry,
		OrderStates: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: cfg.ServiceName,
			Name:      "order_state_total",
			Help:      "Number of orders observed by state.",
		}, []string{"state"}),
		StepResults: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: cfg.ServiceName,
			Name:      "saga_step_result_total",
			Help:      "Number of saga step results by step and state.",
		}, []string{"step_name", "state"}),
		HTTPRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: cfg.ServiceName,
			Name:      "http_requests_total",
			Help:      "Number of HTTP requests by method, route, and status.",
		}, []string{"method", "route", "status"}),
		GRPCRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: cfg.ServiceName,
			Name:      "grpc_requests_total",
			Help:      "Number of gRPC requests by step and status.",
		}, []string{"step_name", "status"}),
		BrokerEvents: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: cfg.ServiceName,
			Name:      "broker_events_total",
			Help:      "Number of broker events by step, event type, and state.",
		}, []string{"step_name", "event_type", "state"}),
	}

	registry.MustRegister(collector.OrderStates, collector.StepResults, collector.HTTPRequests, collector.GRPCRequests, collector.BrokerEvents)

	return collector
}
