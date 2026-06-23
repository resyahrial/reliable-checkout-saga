package grpc

import "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"

type Server struct {
	Network string
}

func New(_ config.Config) Server {
	return Server{Network: "tcp"}
}
