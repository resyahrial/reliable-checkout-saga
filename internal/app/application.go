package app

import (
	"fmt"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/broker"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
	platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/observability"
	"github.com/rs/zerolog"
)

type Application struct {
	Config        config.Config
	Logger        zerolog.Logger
	Observability *observability.Runtime
	Broker        *broker.Broker
	Database      database.Connection
	Migrations    []database.Migration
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

	sharedBroker := broker.New(cfg)
	application := Application{
		Config:        cfg,
		Logger:        telemetry.Logger,
		Observability: telemetry,
		Broker:        &sharedBroker,
	}

	connection, err := database.New(cfg)
	if err != nil {
		return Application{}, fmt.Errorf("create database connection: %w", err)
	}

	migrationSet := database.NewMigrationSet()
	application.Database = connection

	for _, module := range modules {
		if module == nil {
			_ = application.Database.Close()
			return Application{}, fmt.Errorf("module is required")
		}

		if err := module.Register(platformmodule.Hooks{
			Observability: telemetry,
			Broker:        application.Broker,
			Database:      &application.Database,
			Migrations:    migrationSet,
		}); err != nil {
			_ = application.Broker.Close()
			_ = application.Database.Close()
			return Application{}, fmt.Errorf("register module %q: %w", module.Name(), err)
		}

		application.Modules = append(application.Modules, RegisteredModule{Name: module.Name(), Contract: module.Contract()})
	}

	application.Migrations = migrationSet.Migrations()

	return application, nil
}

func (a *Application) Close() error {
	if err := a.Broker.Close(); err != nil {
		_ = a.Database.Close()
		return err
	}

	return a.Database.Close()
}
