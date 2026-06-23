package app

import (
	"strings"
	"testing"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/inventory"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/ledger"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/notification"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/order"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/payment"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
	platformmodule "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/module"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/observability"
)

func TestNewRegistersModulesInCompositionRoot(t *testing.T) {
	t.Parallel()

	telemetry, err := observability.New(config.Config{ServiceName: "checkoutd", Environment: "test", DatabaseURL: "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable", OTLPEndpoint: ""})
	if err != nil {
		t.Fatalf("observability.New() error = %v", err)
	}
	defer telemetry.Close()

	application, err := New(config.Config{DatabaseURL: "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable"}, telemetry,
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

	if application.Database.Driver != database.DriverPostgres {
		t.Fatalf("database driver = %q, want %q", application.Database.Driver, database.DriverPostgres)
	}

	if application.Broker == nil {
		t.Fatal("broker should be initialized")
	}

	if application.Broker.Publisher == nil {
		t.Fatal("broker publisher should be initialized")
	}

	if application.Broker.Subscriber == nil {
		t.Fatal("broker subscriber should be initialized")
	}

	if application.Database.DSN != "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable" {
		t.Fatalf("database DSN = %q", application.Database.DSN)
	}

	if len(application.Migrations) != 6 {
		t.Fatalf("migration count = %d, want 6", len(application.Migrations))
	}

	wantModules := []string{"inventory", "ledger", "notification", "order", "payment", "saga"}
	gotModules := migrationModules(application.Migrations)
	if len(gotModules) != len(wantModules) {
		t.Fatalf("migration module count = %d, want %d", len(gotModules), len(wantModules))
	}

	for i := range wantModules {
		if gotModules[i] != wantModules[i] {
			t.Fatalf("migration module[%d] = %q, want %q", i, gotModules[i], wantModules[i])
		}
	}

	assertMigrationContains(t, application.Migrations, "notification", "CREATE TABLE notifications")
	assertMigrationContains(t, application.Migrations, "ledger", "CREATE TRIGGER ledger_entries_prevent_update")
	assertMigrationContains(t, application.Migrations, "ledger", "CREATE TRIGGER ledger_entries_prevent_delete")

	if err := application.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	if !application.Database.Closed {
		t.Fatal("database should be closed after application close")
	}
}

func TestNewRequiresDatabaseConfiguration(t *testing.T) {
	t.Parallel()

	telemetry, err := observability.New(config.Config{ServiceName: "checkoutd", Environment: "test", OTLPEndpoint: ""})
	if err != nil {
		t.Fatalf("observability.New() error = %v", err)
	}
	defer telemetry.Close()

	_, err = New(config.Config{}, telemetry, order.New())
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func TestNewCapturesModuleContracts(t *testing.T) {
	t.Parallel()

	telemetry, err := observability.New(config.Config{ServiceName: "checkoutd", Environment: "test", DatabaseURL: "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable", OTLPEndpoint: ""})
	if err != nil {
		t.Fatalf("observability.New() error = %v", err)
	}
	defer telemetry.Close()

	application, err := New(config.Config{DatabaseURL: "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable"}, telemetry,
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

func TestNewPassesSharedBrokerToModules(t *testing.T) {
	t.Parallel()

	telemetry, err := observability.New(config.Config{ServiceName: "checkoutd", Environment: "test", DatabaseURL: "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable", OTLPEndpoint: ""})
	if err != nil {
		t.Fatalf("observability.New() error = %v", err)
	}
	defer telemetry.Close()

	module := &capturingModule{}
	application, err := New(config.Config{DatabaseURL: "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable"}, telemetry, module)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if module.hooks.Broker == nil {
		t.Fatal("module broker hook should be initialized")
	}

	if module.hooks.Broker != application.Broker {
		t.Fatal("module should receive the shared application broker")
	}

	if module.hooks.Broker.Publisher == nil || module.hooks.Broker.Subscriber == nil {
		t.Fatal("shared broker should expose publisher and subscriber")
	}

	if err := application.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

type capturingModule struct {
	hooks platformmodule.Hooks
}

func (m *capturingModule) Name() string {
	return "capturing"
}

func (m *capturingModule) Contract() platformmodule.Contract {
	return platformmodule.Contract{ProtoPackage: "test", ServiceName: "CapturingService"}
}

func (m *capturingModule) Register(hooks platformmodule.Hooks) error {
	m.hooks = hooks
	return nil
}

func moduleNames(modules []RegisteredModule) []string {
	names := make([]string, 0, len(modules))
	for _, module := range modules {
		names = append(names, module.Name)
	}

	return names
}

func migrationModules(migrations []database.Migration) []string {
	seen := make(map[string]struct{}, len(migrations))
	modules := make([]string, 0, len(migrations))

	for _, migration := range migrations {
		if _, ok := seen[migration.Module]; ok {
			continue
		}

		seen[migration.Module] = struct{}{}
		modules = append(modules, migration.Module)
	}

	return modules
}

func assertMigrationContains(t *testing.T, migrations []database.Migration, module string, want string) {
	t.Helper()

	for _, migration := range migrations {
		if migration.Module == module && strings.Contains(migration.UpSQL, want) {
			return
		}
	}

	t.Fatalf("no %q migration contains %q", module, want)
}
