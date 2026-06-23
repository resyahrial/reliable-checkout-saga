package migrations

import (
	_ "embed"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

//go:embed 001_orders.sql
var ordersSQL string

func All() []database.Migration {
	return []database.Migration{{
		Module: "order",
		Name:   "001_orders",
		UpSQL:  ordersSQL,
	}}
}
