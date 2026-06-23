# reliable-checkout-saga

## Testing Rules Baseline

- Domain rules belong in `internal/modules/<module>/domain` unit tests.
- Service behavior belongs in `internal/modules/<module>/service` tests and must execute public service methods.
- Service packages own the repository interfaces they depend on.
- Repository replacements in service tests use generated mocks from `internal/modules/<module>/service/mocks`.
- Regenerate mocks with `go generate ./internal/testingrules`.
- Do not add controller-only tests.
- Do not add repository-only tests.
- Do not add generated-code tests.
