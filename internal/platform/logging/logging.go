package logging

import (
	"os"

	kitlog "github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

func New(cfg config.Config) kitlog.Logger {
	logger := kitlog.NewLogfmtLogger(kitlog.NewSyncWriter(os.Stderr))
	logger = kitlog.With(logger, "service", cfg.ServiceName, "env", cfg.Environment)
	logger = level.NewFilter(logger, level.AllowAll())
	return kitlog.With(logger, "ts", kitlog.DefaultTimestampUTC)
}
