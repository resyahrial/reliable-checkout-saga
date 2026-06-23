package metrics

import "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"

type Collector struct {
	Namespace string
}

func New(cfg config.Config) Collector {
	return Collector{Namespace: cfg.ServiceName}
}
