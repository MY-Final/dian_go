# Ping Pong Example

Implement the first registered plugin/example that replies `pong` to normalized `ping` messages in groups and C2C conversations.

## Acceptance

- `cmd/qqbot` registers the pingpong plugin at compile time.
- Exact normalized text `ping` replies with `pong` through `MessageService.Reply`.
- The same handler works for group and C2C conversations.
- Plugin and local end-to-end tests pass.

## Result

- Added compile-time pingpong plugin registration in `cmd/qqbot`.
- Exact `ping` messages reply with `pong` through the unified reply service.
- Added plugin unit test and local HTTP/WebSocket end-to-end test.
- Verified with `go test ./...`.
