# Vote Mute Panel Verification

## Goal

Complete tests, documentation, and task records for the management panel.

## Modules

- `plugins/votemute/*_test.go`
- `docs/votemute.md`
- `task/achieved/024-votemute-panel-verification.md`

## Requirements

- Test standalone package boundaries through imports and public interfaces.
- Test menu/list/actions, pagination, permissions, stale callbacks, and API failures.
- Document commands, buttons, rules, configuration, and full-message/@-message behavior.

## Acceptance

- `go test ./...` passes.
- `go vet ./...` passes.
- `git diff --check` passes.
- All tasks are archived only after implementation results are recorded.

## Result

- Added `panel_test.go` and expanded plugin fakes to verify views, pagination, permissions, stale/cross-group callbacks, parser safety, and API failures.
- Added standalone package documentation in `docs/votemute.md`.
- Removed the monolithic implementation and retained the public `votemute.New()` plugin entrypoint.

## Verification

- `go test ./...` passes.
- `go vet ./...` passes.
- `git diff --check` passes.
- `go test -race ./...` was attempted but the current environment has `CGO_ENABLED=0`; Go requires CGO for the race detector on this Windows setup.

## Remaining Notes

- No live NapCat or official QQ smoke test was run in this implementation pass; the unit tests use credential-free fakes.
