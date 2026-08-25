# Vote Mute Panel Boundary

## Goal

Refactor the vote-mute plugin into standalone responsibility-focused files and define its action/state protocol.

## Modules

- `plugins/votemute/config.go`
- `plugins/votemute/model.go`
- `plugins/votemute/action.go`
- `plugins/votemute/plugin.go`

## Requirements

- Keep imports limited to the standard library and `pkg/qqbot`.
- Preserve existing vote rules and public plugin name.
- Define versioned action encoding for menu, list, vote, unmute, cancel, refresh, and pagination actions.
- Keep state synchronized and make stale actions safe.

## Acceptance

- Plugin setup and lifecycle remain compatible with `cmd/qqbot`.
- Existing vote behavior remains covered by tests.
- No plugin file imports `internal/qq`.

## Result

- Split the former monolithic plugin into responsibility-focused files for configuration, state, action encoding, command handling, views, lists, interactions, and vote transitions.
- Added versioned `votemute:v1:<kind>:<args...>` actions and standard-library-only member encoding.
- Kept the plugin boundary limited to `pkg/qqbot` plus the standard library.

## Verification

- `go test ./...` passes, including existing vote behavior tests.
- `go vet ./...` and `git diff --check` pass.
