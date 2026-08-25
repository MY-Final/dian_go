# Unified Message Services

Implement text/markdown output models, group and C2C send/reply adapters, reply metadata, and request/response tests.

## Acceptance

- Text and Markdown messages use the correct group/C2C endpoints.
- Reply adds message ID and sequence metadata.
- Unsupported targets and empty messages return clear errors.
- HTTP request paths, auth, body, and response decoding have tests.
