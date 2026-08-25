# Deduplication and Ordered Dispatch

Implement in-memory duplicate detection, event registration, per-conversation ordered queues, bounded backpressure, handler timeout, and isolated handler errors.

## Acceptance

- Duplicate keys are suppressed within configured TTL/capacity.
- Same-conversation events complete in submission order.
- Different conversations can process concurrently.
- Queue capacity applies backpressure instead of silently dropping values.
- Handler timeout and errors are observable and isolated.
