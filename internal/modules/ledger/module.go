package ledger

import platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"

type Module struct{}

func New() Module {
	return Module{}
}

func (Module) Name() string {
	return "ledger"
}

func (Module) Register(platformmodule.Hooks) error {
	return nil
}
