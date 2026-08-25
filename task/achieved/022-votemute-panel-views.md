# Vote Mute Panel Views

## Goal

Implement the panel, rules, active-vote view, live mute list, pagination, and consistent Markdown/button rendering.

## Modules

- `plugins/votemute/menu.go`
- `plugins/votemute/list.go`
- `plugins/votemute/commands.go`

## Requirements

- `投票禁言` and `禁言插件` open the panel.
- Menu buttons navigate to rules, active votes, and mute list.
- Mute list uses `GroupService.GetMuteStatus` and never displays raw member IDs.
- Pagination stays within QQ keyboard limits.
- Each view provides refresh and return actions where applicable.

## Acceptance

- Empty and non-empty list states render correctly.
- Multiple pages render correct entries and navigation buttons.
- Menu commands do not create a vote accidentally.

## Result

- Added the Markdown management panel, rules page, active-vote page, live mute list, refresh/return navigation, and paginated administrator-only unmute buttons.
- Added command aliases and preserved support for both full-group and @-message event delivery through `OnMessage`.
- Added `docs/votemute.md` with commands, rules, configuration, and permission behavior.

## Verification

- Unit tests cover panel rendering, empty/non-empty list behavior, and multi-page navigation.
- `go test ./...` passes.
