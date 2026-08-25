# Vote Mute Management Panel

## Goal

Evolve `plugins/votemute` into a standalone, reusable QQ group moderation plugin with a Markdown panel, inline keyboard navigation, live mute lists, active-vote views, and administrator-only moderation actions.

## Public Boundary

The plugin must import only `dian_go/pkg/qqbot` and the Go standard library. It must not import `internal/qq`, depend on `cmd/qqbot`, or rely on package-private framework types. The plugin directory is organized by responsibility so it can be copied into another bot project with minimal adaptation.

## User Experience

- `投票禁言` or `禁言插件` opens the panel.
- `投票禁言 @成员 [minutes]` starts a vote; omitted duration defaults to 10 minutes and bare numbers are minutes.
- The panel exposes menu, current mute list, active votes, rules, refresh, and return actions.
- Successful mute messages expose an administrator-only unmute button.
- Lists paginate within QQ keyboard limits and stale buttons fail safely.

## Rules

- Three unique yes votes are required by default; the initiator counts as the first yes vote.
- Only ordinary members can be targets; owners, administrators, bots, unknown-role targets, and self-targets are rejected.
- All members may view lists and vote; only administrators may unmute or cancel votes.
- Mute state is read from the live GroupService; active vote state remains in memory.

## Verification

- Unit tests cover parsing, state transitions, actions, pagination, permissions, stale buttons, and API failures.
- Service tests verify list and unmute requests.
- `go test ./...`, `go vet ./...`, and `git diff --check` pass.
