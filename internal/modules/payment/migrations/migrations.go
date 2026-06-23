package migrations

import (
	_ "embed"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

//go:embed 001_payments.sql
var paymentsSQL string

func All() []database.Migration {
	return []database.Migration{{
		Module: "payment",
		Name:   "001_payments",
		UpSQL:  paymentsSQL,
	}}
}
