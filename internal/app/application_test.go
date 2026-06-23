package app

import (
	"testing"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/inventory"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/ledger"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/notification"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/order"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/payment"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/observability"
)

func TestNewRegistersModulesInCompositionRoot(t *testing.T) {
	t.Parallel()

	telemetry, err := observability.New(config.Config{ServiceName: "checkoutd", Environment: "test", OTLPEndpoint: ""})
	if err != nil {
		t.Fatalf("observability.New() error = %v", err)
	}
	defer telemetry.Close()

	application, err := New(config.Config{}, telemetry,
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

func TestNewCapturesModuleContracts(t *testing.T) {
	t.Parallel()

	telemetry, err := observability.New(config.Config{ServiceName: "checkoutd", Environment: "test", OTLPEndpoint: ""})
	if err != nil {
		t.Fatalf("observability.New() error = %v", err)
	}
	defer telemetry.Close()

	application, err := New(config.Config{}, telemetry,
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

	want := map[string]struct {
		protoPackage string
		serviceName  string
		exposesHTTP  bool
	}{
		"order":        {protoPackage: "reliablecheckoutsaga.order.v1", serviceName: "OrderService", exposesHTTP: true},
		"saga":         {protoPackage: "reliablecheckoutsaga.saga.v1", serviceName: "SagaService", exposesHTTP: false},
		"inventory":    {protoPackage: "reliablecheckoutsaga.inventory.v1", serviceName: "InventoryService", exposesHTTP: false},
		"payment":      {protoPackage: "reliablecheckoutsaga.payment.v1", serviceName: "PaymentService", exposesHTTP: false},
		"ledger":       {protoPackage: "reliablecheckoutsaga.ledger.v1", serviceName: "LedgerService", exposesHTTP: false},
		"notification": {protoPackage: "reliablecheckoutsaga.notification.v1", serviceName: "NotificationService", exposesHTTP: false},
	}

	for _, module := range application.Modules {
		contract, ok := want[module.Name]
		if !ok {
			t.Fatalf("unexpected module %q", module.Name)
		}

		if module.Contract.ProtoPackage != contract.protoPackage {
			t.Fatalf("module %q proto package = %q, want %q", module.Name, module.Contract.ProtoPackage, contract.protoPackage)
		}

		if module.Contract.ServiceName != contract.serviceName {
			t.Fatalf("module %q service name = %q, want %q", module.Name, module.Contract.ServiceName, contract.serviceName)
		}

		if module.Contract.ExposesHTTP != contract.exposesHTTP {
			t.Fatalf("module %q exposes HTTP = %t, want %t", module.Name, module.Contract.ExposesHTTP, contract.exposesHTTP)
		}
	}
}

func TestNewRequiresObservabilityRuntime(t *testing.T) {
	t.Parallel()

	_, err := New(config.Config{}, nil, order.New())
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func moduleNames(modules []RegisteredModule) []string {
	names := make([]string, 0, len(modules))
	for _, module := range modules {
		names = append(names, module.Name)
	}

	return names
}
