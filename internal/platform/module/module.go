package module

import kitlog "github.com/go-kit/kit/log"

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
	Logger kitlog.Logger
}
