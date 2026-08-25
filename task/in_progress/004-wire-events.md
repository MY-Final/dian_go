# QQ Wire Events and Normalization

Implement raw Gateway payloads and typed decoding for group/C2C messages, join requests, member events, with normalized public event types and raw payload preservation.

## Acceptance

- Group @ and C2C payloads produce the same public message abstraction with correct conversation IDs.
- Message scene extensions are available as a key/value map.
- Join request and member events decode into typed public event data.
- Unknown payload data is preserved without crashing dispatch.
- JSON fixtures and normalization tests are included.
