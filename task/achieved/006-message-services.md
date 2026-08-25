# Unified Message Services

Implement text/markdown output models, group and C2C send/reply adapters, reply metadata, and request/response tests.

## Acceptance

- Text and Markdown messages use the correct group/C2C endpoints.
- Reply adds message ID and sequence metadata.
- Unsupported targets and empty messages return clear errors.
- HTTP request paths, auth, body, and response decoding have tests.

## Result

- Implemented unified text/Markdown send and reply adapters for group and C2C targets.
- Implemented typed group mute, mute status, join request list, approve, and decline operations.
- Added HTTP tests for paths, authorization, request bodies, response decoding, and invalid inputs.
- Verified with `go test ./...`.
