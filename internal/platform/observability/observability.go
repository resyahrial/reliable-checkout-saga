package observability

import (
	kitlog "github.com/go-kit/kit/log"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/logging"
)

type Observability struct {
	Logger kitlog.Logger
}

func New(cfg config.Config) Observability {
	return Observability{Logger: logging.New(cfg)}
}

func (o Observability) Close() error {
	return nil
}
