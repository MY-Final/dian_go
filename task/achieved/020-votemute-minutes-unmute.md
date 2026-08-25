# Vote Mute Minutes And Unmute

## Goal

Make vote-mute durations use minutes for bare numeric input and provide a safe unmute button after a successful mute.

## Requirements

- No duration means the configured default, 10 minutes by default.
- `投票禁言 @成员 10` means 10 minutes.
- Keep explicit duration forms such as `10m`, `1h`, and `1d` compatible.
- Reject zero, negative, invalid, and over-30-day durations.
- Add an administrator-only callback button to the successful mute result.
- Clicking the button acknowledges the interaction and calls `GroupService.Unmute` for the same group/member.

## Acceptance

- Duration parsing and default behavior are covered by tests.
- Successful mute output contains an unmute button.
- The unmute callback calls the typed service once and reports API errors.
- `go test ./...` and `go vet ./...` pass.

## Result

- Bare numeric durations now use minutes; no duration keeps the 10-minute default.
- Explicit `m`, `h`, and `d` forms remain supported, with a 30-day maximum.
- Successful mute results now include an administrator-only `解除禁言` callback button.
- The callback acknowledges the interaction and calls `GroupService.Unmute` for the original target.
- Updated usage documentation and added duration/button/unmute tests.

## Verification

- `go test ./...`
- `go vet ./...`
- `git diff --check`
