package module

import kitlog "github.com/go-kit/kit/log"

type Module interface {
	Name() string
	Register(Hooks) error
}

type Hooks struct {
	Logger kitlog.Logger
}
