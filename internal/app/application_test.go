package app

import (
	"testing"

	kitlog "github.com/go-kit/kit/log"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/inventory"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/ledger"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/notification"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/order"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/payment"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

func TestNewRegistersModulesInCompositionRoot(t *testing.T) {
	t.Parallel()

	application, err := New(config.Config{}, kitlog.NewNopLogger(),
		order.New(),
		saga.New(),
		inventory.New(),
		payment.New(),
		ledger.New(),
		notification.New(),
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	got := moduleNames(application.Modules)
	want := []string{"order", "saga", "inventory", "payment", "ledger", "notification"}

	if len(got) != len(want) {
		t.Fatalf("module count = %d, want %d", len(got), len(want))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("module[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func moduleNames(modules []RegisteredModule) []string {
	names := make([]string, 0, len(modules))
	for _, module := range modules {
		names = append(names, module.Name)
	}

	return names
}
