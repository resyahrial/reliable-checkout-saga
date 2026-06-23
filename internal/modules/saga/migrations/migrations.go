package migrations

import (
	_ "embed"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

//go:embed 001_saga_store.sql
var sagaStoreSQL string

func All() []database.Migration {
	return []database.Migration{{
		Module: "saga",
		Name:   "001_saga_store",
		UpSQL:  sagaStoreSQL,
	}}
}
