package saga

import platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"

type Module struct{}

func New() Module {
	return Module{}
}

func (Module) Name() string {
	return "saga"
}

func (Module) Contract() platformmodule.Contract {
	return platformmodule.Contract{
		ProtoPackage: "reliablecheckoutsaga.saga.v1",
		ServiceName:  "SagaService",
	}
}

func (Module) Register(platformmodule.Hooks) error {
	return nil
}
