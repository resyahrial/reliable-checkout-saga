package order

import platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"

type Module struct{}

func New() Module {
	return Module{}
}

func (Module) Name() string {
	return "order"
}

func (Module) Contract() platformmodule.Contract {
	return platformmodule.Contract{
		ProtoPackage: "reliablecheckoutsaga.order.v1",
		ServiceName:  "OrderService",
		ExposesHTTP:  true,
	}
}

func (Module) Register(platformmodule.Hooks) error {
	return nil
}
