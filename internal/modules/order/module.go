package order

import platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"

type Module struct{}

func New() Module {
	return Module{}
}

func (Module) Name() string {
	return "order"
}

func (Module) Register(platformmodule.Hooks) error {
	return nil
}
