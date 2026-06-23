package main

import (
	"os"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/app"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/inventory"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/ledger"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/notification"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/order"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/payment"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/observability"
)

func main() {
	cfg := config.Load()
	telemetry := observability.New(cfg)

	application, err := app.New(cfg, telemetry.Logger,
		order.New(),
		saga.New(),
		inventory.New(),
		payment.New(),
		ledger.New(),
		notification.New(),
	)
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}

	application.Logger.Log("transport", "bootstrap", "msg", "checkoutd initialized", "module_count", len(application.Modules))
	_ = telemetry.Close()
	_ = application.Close()
}
