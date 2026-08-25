# Access Token and HTTP Client

Implement Access Token retrieval/refresh, Authorization handling, HTTP timeouts, status/error decoding, and testable request transport.

## Acceptance

- Access Token is fetched from `/app/getAppAccessToken` and cached until one minute before expiry.
- OpenAPI requests use `Authorization: QQBot <token>`.
- Non-2xx responses preserve status and response body in a typed error.
- Gateway URL lookup and service requests use the same client.
- Unit tests cover refresh and HTTP request behavior.

## Result

- Implemented cached Access Token retrieval and shared authenticated HTTP client.
- Added tests for token caching, Authorization headers, JSON decoding, and typed HTTP errors.
- Verified with `go test ./...`.
