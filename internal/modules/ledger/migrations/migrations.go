package migrations

import (
	_ "embed"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

//go:embed 001_ledger_entries.sql
var ledgerEntriesSQL string

func All() []database.Migration {
	return []database.Migration{{
		Module: "ledger",
		Name:   "001_ledger_entries",
		UpSQL:  ledgerEntriesSQL,
	}}
}
