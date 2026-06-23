package database

import "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"

type Connection struct {
	Driver string
}

func New(_ config.Config) Connection {
	return Connection{Driver: "placeholder"}
}
