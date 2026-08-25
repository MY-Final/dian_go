# QQ Bot Go Framework

## Goal

Build a backend-only Go QQ Bot framework with Gateway lifecycle management, normalized events, unified sending, compile-time plugins, typed group administration APIs, and a ping/pong example.

## Scope

- WebSocket Gateway: token, Hello, Identify, Ready, heartbeat, reconnect, Resume, graceful shutdown.
- Events: `GROUP_AT_MESSAGE_CREATE`, `C2C_MESSAGE_CREATE`, join requests, and group member events as typed normalized events.
- Services: unified message send/reply, group mute APIs, join approval APIs.
- Runtime: YAML configuration with environment overrides, structured logging, in-memory health and dedupe state.
- Plugins: compile-time registration with lifecycle and capability-based context.
- Excluded: web UI, dynamic Go plugins, database, concrete mute/join-approval plugins, external Agent provider.

## Runtime guarantees

- Events for the same conversation are processed in order; different conversations may run concurrently.
- Handler/plugin errors are logged and isolated.
- Queue pressure applies backpressure and does not silently drop events.
- Duplicate message deliveries are deduplicated before business handlers.

## Workflow

Tasks are moved from `task/pending` to `task/in_progress` before implementation and to `task/achieved` after tests and acceptance notes are recorded.
