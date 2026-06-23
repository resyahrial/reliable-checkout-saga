package httpgateway

import "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"

type Server struct {
	Address string
}

func New(_ config.Config) Server {
	return Server{Address: ":8080"}
}
