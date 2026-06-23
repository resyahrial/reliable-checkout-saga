package broker

import "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"

type Broker struct {
	Provider string
}

func New(_ config.Config) Broker {
	return Broker{Provider: "in-memory-placeholder"}
}
