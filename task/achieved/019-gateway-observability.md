# Gateway Observability

## Goal

Make backend startup and Gateway lifecycle visible in the default structured logs.

## Requirements

- Log when Identify or Resume is sent.
- Log `READY` and `RESUMED` with sequence/session information.
- Log enabled plugins during startup.
- Keep ordinary event logs at debug level to avoid flooding full-message mode.
- Do not log access tokens or message contents by default.

## Acceptance

- A successful startup clearly shows Identify sent and Gateway ready.
- Reconnect/resume states are distinguishable.
- Existing tests and `go vet ./...` pass.

## Result

- Added `gateway identify sent` and `gateway resume sent` logs without token values.
- Added `gateway ready` and `gateway resumed` logs with session/sequence data.
- Added enabled-plugin startup logs.
- Added debug-level raw Gateway dispatch logs with event type, event ID, and sequence.
- Added reconnect and invalid-session warning logs.

## Verification

- `go test ./...`
- `go vet ./...`
- `git diff --check`
