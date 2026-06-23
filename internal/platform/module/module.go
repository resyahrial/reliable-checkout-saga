package module

import (
	kitlog "github.com/go-kit/kit/log"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

type Module interface {
	Name() string
	Register(Hooks) error
}

type Hooks struct {
	Logger     kitlog.Logger
	Database   *database.Connection
	Migrations *database.MigrationSet
}
