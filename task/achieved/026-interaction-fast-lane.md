# Interaction Fast Lane

## Goal

Prevent `INTERACTION_CREATE` callbacks from waiting behind slow message handlers
in the same QQ group.

## Modules

- `pkg/qqbot/bot.go`
- `pkg/qqbot/interaction_integration_test.go`

## Requirements

- Group and C2C interactions use dedicated serialized queue keys.
- Button callbacks remain ordered with other interactions in the same chat.
- Existing message and group event ordering remains unchanged.

## Acceptance

- A slow group message handler does not delay an interaction acknowledgement.
- Existing gateway and interaction integration tests pass.

## Result

- Routed group and C2C `INTERACTION_CREATE` events through dedicated serialized
  queue keys, separate from ordinary message and member-event queues.
- Preserved ordering among interactions in the same conversation while keeping
  normal event ordering unchanged.

## Verification

- Added `TestInteractionDoesNotWaitBehindSlowGroupMessage`.
- `go test ./...`, `go vet ./...`, and `git diff --check` pass.
