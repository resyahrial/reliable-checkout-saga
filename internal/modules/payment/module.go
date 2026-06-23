package payment

import platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"

type Module struct{}

func New() Module {
	return Module{}
}

func (Module) Name() string {
	return "payment"
}

func (Module) Register(platformmodule.Hooks) error {
	return nil
}
