# Health and Observability

Implement structured lifecycle logs, connection/event counters, in-memory health snapshot, and configuration diagnostics without adding a web UI or metrics dependency.

## Acceptance

- Log level and text/JSON format follow YAML configuration.
- Gateway connect, hello, identify/resume, disconnect, heartbeat errors, and handler/API failures are logged.
- Health snapshot exposes connection, ready, last heartbeat/event, reconnect count, and processed events.
- No HTTP management page or metrics dependency is introduced.
