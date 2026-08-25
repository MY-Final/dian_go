# Tests and Fixtures

Add unit tests and JSON fixtures for protocol encoding, token refresh, Gateway transitions, event normalization, dedupe, ordering, plugin failures, service requests, and startup validation.

## Acceptance

- `go test ./...` passes.
- Tests cover protocol, token/API, Gateway, normalization, dedupe/dispatch, plugin errors, services, config, and startup validation.
- Fixtures contain representative group and C2C events without secrets.

## Result

- Added protocol, token/API, Gateway, normalization, dedupe, ordered dispatch, plugin, service, configuration, startup, and end-to-end tests.
- Added representative group and C2C JSON fixtures without credentials.
- `go vet ./...` passes and `go test ./...` passes.
- `go test -race ./...` was attempted but the environment has `CGO_ENABLED=0` and no usable C compiler; the race run could not start.
