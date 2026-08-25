# Vote Mute Plugin

## Goal

Add a reusable group vote-mute plugin using QQ inline keyboard buttons and the typed group mute service.

## Rules

- The command is `投票禁言 @成员 [duration]` in a group message addressed to the bot.
- The initiator is counted as the first yes vote; at least 3 unique yes voters are required by default.
- Each voter can have only one current choice and may switch between yes and no before the vote expires.
- A vote is valid for 5 minutes by default; the default mute duration is 10 minutes and cannot exceed 30 days.
- Only one active vote for the same group and target is allowed.
- The target must be a normal member. Owners, administrators, bots, missing-role mentions, and self-targets are rejected.
- A successful vote removes the active vote before calling the mute API, preventing duplicate mutes from repeated callbacks.

## Modules

- Public keyboard/message and interaction APIs in `pkg/qqbot`.
- Interaction normalization in `internal/qq/normalize`.
- Reusable plugin in `plugins/votemute`.
- Compile-time registration in `cmd/qqbot`.

## Acceptance

- Keyboard payloads are encoded correctly.
- Button callbacks are acknowledged through `/interactions/{id}`.
- Three unique yes votes call `GroupService.Mute` once.
- Administrator, owner, bot, unknown-role, self-target, duplicate-vote, expired-vote, and mute-error cases are safe.
- `go test ./...` and `go vet ./...` pass.

## Result

- Added public keyboard button models to `OutgoingMessage` and official interaction response codes.
- Added `INTERACTION_CREATE` normalization and runtime routing, including `/interactions/{id}` acknowledgement for type 11 and 12 callbacks.
- Added `plugins/votemute`, registered by default in `cmd/qqbot`, with 3-vote default threshold, 5-minute window, 10-minute default mute, 30-day maximum, unique voter tracking, and protected-target checks.
- Added configuration and usage documentation in `docs/votemute.md`.
- Added unit, service, normalization, and Gateway-to-interaction integration tests.

## Verification

- `go test ./...`
- `go vet ./...`
- `git diff --check`
