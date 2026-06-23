package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	telemetry, err := observability.New(cfg)
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}

	application, err := app.New(cfg, telemetry,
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

	metricsServer := &http.Server{Addr: cfg.MetricsAddress, Handler: telemetry.MetricsHandler()}
	go func() {
		if serveErr := metricsServer.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			application.Logger.Error().Err(serveErr).Msg("metrics server stopped unexpectedly")
		}
	}()

	application.Logger.Info().Int("module_count", len(application.Modules)).Msg("checkoutd initialized")

	shutdownContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-shutdownContext.Done()

	serverShutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = metricsServer.Shutdown(serverShutdownContext)
	_ = telemetry.Close()
	_ = application.Close()
}
