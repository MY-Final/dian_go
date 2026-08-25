# Gateway Lifecycle

Implement Gateway URL lookup, WebSocket Hello, Identify, Ready, heartbeat, serialized writes, graceful shutdown, reconnect backoff, and Resume fallback.

## Acceptance

- Gateway sends Identify after Hello when no session exists.
- Heartbeats use the latest sequence and writes are serialized.
- READY stores session state; reconnect attempts Resume.
- Invalid Session clears state and falls back to Identify.
- Context cancellation closes the connection cleanly.
- Protocol behavior has unit/integration tests using a local WebSocket server.
