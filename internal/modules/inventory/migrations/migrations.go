package migrations

import (
	_ "embed"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

//go:embed 001_inventory_reservations.sql
var inventoryReservationsSQL string

func All() []database.Migration {
	return []database.Migration{{
		Module: "inventory",
		Name:   "001_inventory_reservations",
		UpSQL:  inventoryReservationsSQL,
	}}
}
