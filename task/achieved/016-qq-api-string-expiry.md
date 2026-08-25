# Support String Access Token Expiry

## Goal

Make the QQ access-token client accept the `expires_in` representation returned by the live QQ API, including quoted numeric values.

## Modules

- `internal/qq/auth/token.go`
- `internal/qq/auth/token_test.go`

## Dependencies

- Existing access-token manager and cache tests.

## Requirements

- Preserve support for numeric JSON `expires_in` values.
- Accept quoted numeric JSON `expires_in` values.
- Return a clear decode error for invalid expiry values.
- Keep credentials out of source, tests, logs, and task files.

## Acceptance

- `go test ./internal/qq/auth ./pkg/qqbot` passes.
- The official bot starts through the live Gateway with the configured local credentials.
- NapCat can send `ping` to the test group and `get_msg` confirms the official bot replied `pong`.

## Test Requirements

- Unit test numeric expiry parsing through the existing cache test.
- Unit test quoted expiry parsing.
- Perform one live NapCat HTTP and Gateway smoke test without recording secrets.

## Result

- Updated the token response decoder to accept numeric and quoted numeric `expires_in` values.
- Added a regression test for the quoted representation.
- NapCat HTTP status and login checks passed; private message ID `1687118881` was accepted.
- The official bot connected to Gateway, NapCat sent group `ping` message ID `319593517`, and official bot `DianDian` replied `pong` with message ID `1407131942`.
- `get_msg` confirmed the reply was a group message from user `3889700568` with raw content `pong`.
- No credentials were written to tracked files.

## Verification

- `go test ./internal/qq/auth ./pkg/qqbot`
- `go test ./...`
- `go vet ./...`
