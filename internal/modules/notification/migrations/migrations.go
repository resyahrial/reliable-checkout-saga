package migrations

import (
	_ "embed"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

//go:embed 001_notifications.sql
var notificationsSQL string

func All() []database.Migration {
	return []database.Migration{{
		Module: "notification",
		Name:   "001_notifications",
		UpSQL:  notificationsSQL,
	}}
}
