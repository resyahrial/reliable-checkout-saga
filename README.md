# reliable-checkout-saga

## Observability Foundation

This service now uses one centralized observability runtime for:

- `zerolog` structured application logging
- Prometheus-compatible metrics
- OpenTelemetry tracing

The shared runtime lives in `internal/platform/observability` and provides:

- contextual log field helpers for `trace_id`, `order_id`, `saga_id`, `step_name`, `state`, `event_type`, and `idempotency_key`
- shared HTTP middleware
- shared gRPC unary interceptor
- shared broker handler wrapper
- canonical business step naming for `CreateOrder`, `StartSaga`, `ReserveInventory`, `AuthorizePayment`, `CapturePayment`, `RecordLedgerEntry`, `ConfirmOrder`, and `SendNotification`

## Local Stack

Start Grafana, Prometheus, Loki, and Tempo:

```bash
docker compose -f deployments/observability/docker-compose.yml up
```

Default endpoints:

- Grafana: `http://localhost:3000`
- Prometheus: `http://localhost:9091`
- Loki: `http://localhost:3100`
- Tempo: `http://localhost:3200`
- Application metrics: `http://localhost:9090/metrics`

Runtime configuration:

- `CHECKOUT_SERVICE_NAME`
- `CHECKOUT_ENV`
- `CHECKOUT_METRICS_ADDRESS`
- `CHECKOUT_OTLP_ENDPOINT`
- `CHECKOUT_OTLP_INSECURE`

## Testing Rules Baseline

- Domain rules belong in `internal/modules/<module>/domain` unit tests.
- Service behavior belongs in `internal/modules/<module>/service` tests and must execute public service methods.
- Service packages own the repository interfaces they depend on.
- Repository replacements in service tests use generated mocks from `internal/modules/<module>/service/mocks`.
- Regenerate mocks with `go generate ./internal/testingrules`.
- Do not add controller-only tests.
- Do not add repository-only tests.
- Do not add generated-code tests.
