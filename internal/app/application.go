package app

import (
	"fmt"

	kitlog "github.com/go-kit/kit/log"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"
)

type Application struct {
	Config  config.Config
	Logger  kitlog.Logger
	Modules []RegisteredModule
}

type RegisteredModule struct {
	Name     string
	Contract platformmodule.Contract
}

func New(cfg config.Config, logger kitlog.Logger, modules ...platformmodule.Module) (Application, error) {
	if logger == nil {
		return Application{}, fmt.Errorf("logger is required")
	}

	application := Application{
		Config: cfg,
		Logger: logger,
	}

	for _, module := range modules {
		if module == nil {
			return Application{}, fmt.Errorf("module is required")
		}

		if err := module.Register(platformmodule.Hooks{Logger: logger}); err != nil {
			return Application{}, fmt.Errorf("register module %q: %w", module.Name(), err)
		}

		application.Modules = append(application.Modules, RegisteredModule{Name: module.Name(), Contract: module.Contract()})
	}

	return application, nil
}

func (a Application) Close() error {
	return nil
}
