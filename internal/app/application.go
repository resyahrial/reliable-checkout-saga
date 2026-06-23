package app

import (
	"fmt"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/observability"
	"github.com/rs/zerolog"
)

type Application struct {
	Config        config.Config
	Logger        zerolog.Logger
	Observability *observability.Runtime
	Modules       []RegisteredModule
}

type RegisteredModule struct {
	Name     string
	Contract platformmodule.Contract
}

func New(cfg config.Config, telemetry *observability.Runtime, modules ...platformmodule.Module) (Application, error) {
	if telemetry == nil {
		return Application{}, fmt.Errorf("observability runtime is required")
	}

	application := Application{
		Config:        cfg,
		Logger:        telemetry.Logger,
		Observability: telemetry,
	}

	for _, module := range modules {
		if module == nil {
			return Application{}, fmt.Errorf("module is required")
		}

		if err := module.Register(platformmodule.Hooks{Observability: telemetry}); err != nil {
			return Application{}, fmt.Errorf("register module %q: %w", module.Name(), err)
		}

		application.Modules = append(application.Modules, RegisteredModule{Name: module.Name(), Contract: module.Contract()})
	}

	return application, nil
}

func (a Application) Close() error {
	return nil
}
