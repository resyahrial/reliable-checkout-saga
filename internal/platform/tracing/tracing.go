package tracing

import "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"

type Provider struct {
	ServiceName string
}

func New(cfg config.Config) Provider {
	return Provider{ServiceName: cfg.ServiceName}
}
