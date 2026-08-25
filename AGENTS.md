# Repository Guidelines

## Project Structure & Module Organization

Backend-only Go QQ Bot framework targeting Go 1.24+.

- `cmd/qqbot/`: executable entrypoint.
- `pkg/qqbot/`: public APIs, events, plugins, services, storage, and Agent contracts.
- `internal/qq/`: Gateway, auth, HTTP API, wire models, normalization, dedupe, and dispatch.
- `examples/pingpong/` and `plugins/votemute/`: plugin examples and reusable plugins.
- `testdata/events/`: credential-free protocol fixtures.
- `docs/`, `plan/pending/`, and `task/`: architecture notes, approved plans, and task state.

Keep protocol models inside `internal/qq`; plugins should depend on normalized public types and typed services from `pkg/qqbot`.

## Build, Test, and Development Commands

```powershell
go test ./...                          # Test
go vet ./...                           # Static checks
gofmt -w cmd examples pkg internal     # Format
go run ./cmd/qqbot -config config.yaml  # Run
```

The runtime requires QQ credentials. Copy `config.example.yaml` to `config.yaml`, or set `QQBOT_CONFIG`, `QQBOT_APP_ID`, and `QQBOT_CLIENT_SECRET`. Never commit credentials.

## NapCat E2E Test Environment

NapCat is an optional OneBot 11 test transport and is separate from the official QQ Bot Gateway used by `cmd/qqbot`. Do not use NapCat URLs or tokens as official QQ Bot credentials.

Set these environment variables in the local shell; never hardcode them:

```powershell
$env:NAPCAT_WS_URL = "ws://192.168.2.9:13001" # current local test endpoint
$env:NAPCAT_HTTP_URL = "http://<napcat-host>:<http-port>" # optional
$env:NAPCAT_TOKEN = "<local-napcat-token>"
$env:NAPCAT_TEST_GROUP_ID = "346936752"
```

Use the `napcat-qq-bot-dev` skill's client script to verify connectivity and trigger tests:

```powershell
python <napcat-qq-bot-dev>/scripts/napcat_client.py info
python <napcat-qq-bot-dev>/scripts/napcat_client.py test "ping"
```

The E2E flow sends a OneBot `send_group_msg` request to the test group, then observes the WebSocket event stream for the expected response. Confirm NapCat status before sending; if an HTTP notification fails, report it rather than retrying repeatedly. The NapCat endpoint must be a WebSocket URL (`ws://` or `wss://`); normalize any copied HTTP-style link locally and do not commit the value.

## Coding Style & Naming Conventions

Use `gofmt`, tabs, short package names, GoDoc for exported APIs, and standard initialisms (`ID`, `URL`, `HTTP`, `API`). Keep raw QQ wire data separate from normalized public events; use small capability interfaces, `log/slog`, and wrapped errors.

## Testing Guidelines

Use the standard `testing` package, name tests `Test<Type><Behavior>`, and keep tests beside implementations. Use local HTTP/WebSocket servers and `testdata/events/`; automated tests must not need QQ credentials. Run `go test ./...` and `go vet ./...`; use `-race` when CGO is available.

## Commit & Pull Request Guidelines

Use concise prefixes from history: `feat:`, `fix:`, `test:`, `docs:`, `refactor:`, or `chore:`. Keep commits focused. PRs should describe behavior, verification, configuration/permission impact, and linked task/plan. Never include secrets or live bot identifiers.

## Task Workflow

Move a task from `task/pending/` to `task/in_progress/` before work. Record acceptance and tests, then move it to `task/achieved/`; keep the approved plan in `plan/pending/`.
