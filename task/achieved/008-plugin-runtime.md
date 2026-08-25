# Plugin Runtime

Implement compile-time plugin registration, manifest/intents aggregation, setup/close lifecycle, capability context, plugin configuration, and error isolation.

## Acceptance

- Plugins register at compile time and duplicate names are rejected.
- Plugins can declare required Intents.
- Plugins receive shared typed services, storage, logger, and per-plugin config.
- Disabled plugins do not receive setup callbacks.
- Plugin setup/handler/close errors are logged and do not stop unrelated runtime work.

## Result

- Implemented compile-time registration with duplicate detection.
- Added optional IntentProvider aggregation, per-plugin config, shared Storage, service capabilities, and lifecycle handling.
- Added plugin registration/config tests and pingpong plugin unit test.
- Verified with `go test ./...`.
