package notification

import platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"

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

func (Module) Register(platformmodule.Hooks) error {
	return nil
}
