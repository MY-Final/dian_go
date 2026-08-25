# Vote Mute Panel Actions

## Goal

Implement button callback routing, administrator-only unmute/cancel actions, vote refresh, and stale-action handling.

## Modules

- `plugins/votemute/interactions.go`
- `plugins/votemute/votes.go`

## Requirements

- Every callback is acknowledged promptly.
- Only administrators can unmute or cancel.
- Vote and list actions are scoped to the callback group.
- Expired, invalid, duplicate, and unknown actions return a safe response.
- Mute and unmute API errors are shown without corrupting state.

## Acceptance

- Three votes call mute once and render the unmute action.
- Unmute action calls `GroupService.Unmute` once.
- Cancel and stale actions cannot alter unrelated groups or votes.

## Result

- Added versioned callback routing for menu, list, vote, cancel, and unmute actions.
- Added administrator-only cancel buttons and prompt callback acknowledgements.
- Expired, malformed, duplicate, and cross-group actions return safe responses.
- Failed mute operations restore the completed vote so it can be retried; unmute failures are reported without changing plugin state.

## Verification

- Tests cover three-vote completion, unmute invocation, administrator button permissions, cancellation, stale actions, cross-group isolation, and API failure behavior.
- `go test ./...` and `go vet ./...` pass.
