package order

import (
	"fmt"

	modulemigrations "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/order/migrations"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/order/repository"
	platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"
)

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

func (Module) Register(hooks platformmodule.Hooks) error {
	if hooks.Database == nil || hooks.Migrations == nil {
		return fmt.Errorf("storage hooks are required")
	}

	_ = repository.NewPostgres(hooks.Database)
	hooks.Migrations.Register(modulemigrations.All()...)
	return nil
}
