# Tests and Fixtures

Add unit tests and JSON fixtures for protocol encoding, token refresh, Gateway transitions, event normalization, dedupe, ordering, plugin failures, service requests, and startup validation.

## Acceptance

- `go test ./...` passes.
- Tests cover protocol, token/API, Gateway, normalization, dedupe/dispatch, plugin errors, services, config, and startup validation.
- Fixtures contain representative group and C2C events without secrets.
