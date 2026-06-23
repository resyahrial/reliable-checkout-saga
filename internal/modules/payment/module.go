package payment

import (
	"fmt"

	modulemigrations "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/payment/migrations"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/payment/repository"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/payment/service"
	platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"
)

type Module struct{}

func New() Module {
	return Module{}
}

func (Module) Name() string {
	return "payment"
}

func (Module) Contract() platformmodule.Contract {
	return platformmodule.Contract{
		ProtoPackage: "reliablecheckoutsaga.payment.v1",
		ServiceName:  "PaymentService",
	}
}

func (Module) Register(hooks platformmodule.Hooks) error {
	if hooks.Database == nil || hooks.Migrations == nil {
		return fmt.Errorf("storage hooks are required")
	}

	repository := repository.NewPostgres(hooks.Database)
	_ = service.New(repository, hooks.Broker)
	hooks.Migrations.Register(modulemigrations.All()...)
	return nil
}
