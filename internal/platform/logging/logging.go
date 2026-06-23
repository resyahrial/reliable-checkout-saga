package logging

import (
	"io"
	"os"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"github.com/rs/zerolog"
)

func New(cfg config.Config) zerolog.Logger {
	return NewWithWriter(cfg, os.Stderr)
}

func NewWithWriter(cfg config.Config, writer io.Writer) zerolog.Logger {
	return zerolog.New(writer).With().Timestamp().Str("service", cfg.ServiceName).Str("env", cfg.Environment).Logger()
}
