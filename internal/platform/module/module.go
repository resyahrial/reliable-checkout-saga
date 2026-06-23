package module

import (
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/broker"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/observability"
)

type Module interface {
	Name() string
	Contract() Contract
	Register(Hooks) error
}

type Contract struct {
	ProtoPackage string
	ServiceName  string
	ExposesHTTP  bool
}

type Hooks struct {
	Observability *observability.Runtime
	Broker        *broker.Broker
	Database      *database.Connection
	Migrations    *database.MigrationSet
}
