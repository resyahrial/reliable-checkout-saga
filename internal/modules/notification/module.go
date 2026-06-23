package notification

import (
	"fmt"

	modulemigrations "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/notification/migrations"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/notification/repository"
	platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"
)

type Module struct{}

func New() Module {
	return Module{}
}

func (Module) Name() string {
	return "notification"
}

func (Module) Contract() platformmodule.Contract {
	return platformmodule.Contract{
		ProtoPackage: "reliablecheckoutsaga.notification.v1",
		ServiceName:  "NotificationService",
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
