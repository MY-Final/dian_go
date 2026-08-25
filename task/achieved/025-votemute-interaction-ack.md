# Vote Mute Interaction Acknowledgement

## Goal

Prevent QQ button interactions from showing a timeout when the corresponding
moderation action eventually succeeds.

## Modules

- `plugins/votemute/interactions.go`
- `plugins/votemute/votes.go`
- `plugins/votemute/plugin.go`
- `plugins/votemute/*_test.go`

## Requirements

- A valid button callback must acknowledge the interaction before list queries,
  message sends, mute calls, or unmute calls.
- Background work must use a bounded context and report failures through the
  plugin logger.
- Vote state changes must remain synchronous and protected by the existing
  mutex.

## Acceptance

- A blocked follow-up send does not delay the interaction acknowledgement.
- Existing vote, cancel, unmute, and list behavior remains covered.
- `go test ./...`, `go vet ./...`, and `git diff --check` pass.

## Result

- Button callbacks now acknowledge QQ before running message sends, mute/unmute API calls, or list queries.
- Background actions use a bounded context, are tracked until plugin shutdown, and log failures through the plugin logger.
- Vote state transitions remain synchronous and mutex-protected.

## Verification

- Added `TestInteractionAcknowledgesBeforeFollowUpSend` with a deliberately blocked message service.
- `go test ./...`, `go vet ./...`, and `git diff --check` pass.
