# Listen To Full Group Messages

## Goal

Make the vote-mute plugin work when QQ is configured for full group message delivery, without requiring an @ mention of the bot.

## Requirements

- Register the command through the framework's unified `OnMessage` stream.
- Continue accepting `GROUP_AT_MESSAGE_CREATE` messages.
- Ignore C2C messages and unrelated group messages.
- Do not register both specific and unified handlers, which would process @ messages twice.

## Acceptance

- A `GROUP_MESSAGE_CREATE` event containing `投票禁言` creates one vote card.
- A `GROUP_AT_MESSAGE_CREATE` event follows the same path.
- Existing protected-target and vote-count tests remain green.
- `go test ./...` and `go vet ./...` pass.

## Result

- Changed `plugins/votemute` from an event-specific handler to `Events.OnMessage`.
- The plugin still filters to group conversations, so C2C messages remain ignored.
- Added a regression test for `GROUP_MESSAGE_CREATE` full-message mode.
- @-message and full-message paths now share one handler and cannot double-process the same event.

## Verification

- `go test ./...`
- `go vet ./...`
- `git diff --check`
