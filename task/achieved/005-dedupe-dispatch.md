# Deduplication and Ordered Dispatch

Implement in-memory duplicate detection, event registration, per-conversation ordered queues, bounded backpressure, handler timeout, and isolated handler errors.

## Acceptance

- Duplicate keys are suppressed within configured TTL/capacity.
- Same-conversation events complete in submission order.
- Different conversations can process concurrently.
- Queue capacity applies backpressure instead of silently dropping values.
- Handler timeout and errors are observable and isolated.

## Result

- Implemented TTL/capacity-bounded in-memory dedupe cache.
- Implemented per-conversation ordered dispatcher with bounded queues and context backpressure.
- Bot handlers run with configured timeouts and errors are logged without stopping dispatch.
- Added dedupe and ordering/concurrency tests.
- Verified with `go test ./...`.
