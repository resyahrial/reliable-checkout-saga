package database

import (
	"testing"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

func TestNewUsesPostgresConfiguration(t *testing.T) {
	t.Parallel()

	connection, err := New(config.Config{DatabaseURL: "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if connection.Driver != DriverPostgres {
		t.Fatalf("driver = %q, want %q", connection.Driver, DriverPostgres)
	}

	if connection.DSN != "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable" {
		t.Fatalf("DSN = %q", connection.DSN)
	}

	if err := connection.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	if !connection.Closed {
		t.Fatal("connection should be marked closed")
	}
}

func TestNewRequiresDatabaseURL(t *testing.T) {
	t.Parallel()

	_, err := New(config.Config{})
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func TestMigrationSetSortsByModuleAndName(t *testing.T) {
	t.Parallel()

	set := NewMigrationSet()
	set.Register(
		Migration{Module: "payment", Name: "002_payments"},
		Migration{Module: "order", Name: "001_orders"},
		Migration{Module: "payment", Name: "001_payment_init"},
	)

	migrations := set.Migrations()
	want := []Migration{
		{Module: "order", Name: "001_orders"},
		{Module: "payment", Name: "001_payment_init"},
		{Module: "payment", Name: "002_payments"},
	}

	if len(migrations) != len(want) {
		t.Fatalf("migration count = %d, want %d", len(migrations), len(want))
	}

	for i := range want {
		if migrations[i].Module != want[i].Module || migrations[i].Name != want[i].Name {
			t.Fatalf("migration[%d] = {%q %q}, want {%q %q}", i, migrations[i].Module, migrations[i].Name, want[i].Module, want[i].Name)
		}
	}
}
