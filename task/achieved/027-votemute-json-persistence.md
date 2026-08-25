# Vote Mute JSON Persistence

## Goal

Replace the vote-mute plugin's process-memory vote state with JSON files under
`data/votemute`, while keeping a repository boundary for a later database migration.

## Modules

- `plugins/votemute/repository.go`
- `plugins/votemute/json_repository.go`
- `plugins/votemute/plugin.go`
- `plugins/votemute/commands.go`
- `plugins/votemute/interactions.go`
- `plugins/votemute/votes.go`
- `plugins/votemute/*_test.go`

## Requirements

- Persist active votes and the vote sequence in `data/votemute/votes.json`.
- Restore unexpired votes during plugin setup and remove expired records.
- Write JSON atomically through a temporary file and keep runtime data ignored by Git.
- Keep button acknowledgements independent from disk I/O.
- Expose `VoteRepository` so a database implementation can replace JSON later.

## Acceptance

- A newly created plugin instance restores a vote created by a previous instance.
- Vote creation, vote changes, cancellation, and failed mute recovery update JSON state.
- `go test ./...`, `go vet ./...`, and `git diff --check` pass.

## Result

- Added `VoteRepository` and the default atomic JSON implementation.
- Active votes and the sequence now persist in `data/votemute/votes.json`.
- Setup restores unexpired votes and cleans expired records.
- Vote creation, callback changes, cancellation, and failed mute recovery persist through the repository.
- Added `NewWithDataDir` and `NewWithRepository` for isolated tests and future database adapters.

## Verification

- `TestJSONVoteStateSurvivesPluginRecreation` verifies a new plugin instance restores an active vote.
- `go test ./...`, `go vet ./...`, and `git diff --check` pass.
- Runtime `data/` is ignored by Git.
