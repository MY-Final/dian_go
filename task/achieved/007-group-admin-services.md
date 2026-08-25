# Typed Group Administration Services

Implement group mute status/mutation and join request list/approve/decline APIs behind public typed service interfaces.

## Acceptance

- Group administration methods are exposed through `PluginContext` without internal package imports.
- Mute operations encode add/update/delete semantics and RFC3339 expiry.
- Join approval encodes approve/decline, reason, blacklist, and request ID.
- Platform permission and HTTP errors are returned to plugins and logged by the runtime.
- API behavior is covered by local HTTP tests.

## Result

- Added public typed group administration and join approval interfaces backed by the shared QQ API client.
- Covered mute add/delete/status and join request list/approval request behavior with local HTTP tests.
- Permission and API failures are returned through the service boundary for plugin logging.
- Verified with `go test ./...`.
