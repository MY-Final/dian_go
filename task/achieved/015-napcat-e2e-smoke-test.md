# NapCat E2E Smoke Test

## Goal

Use the configured NapCat OneBot 11 WebSocket to verify online status, private notification, and test-group message delivery.

## Acceptance

- NapCat status reports online and good.
- The requested private notification is accepted.
- One test message is sent to group `346936752` and can be retrieved by message ID.
- Credentials remain in ignored local configuration only.

## Result

- NapCat `get_status`: online and good.
- Private notification to `1150880493` accepted, message ID `55447706`.
- Group message accepted, message ID `537690799`; `get_msg` confirmed `message_sent` in group `346936752` with content `dian_go NapCat E2E ping`.
- HTTP port probe returned `426 Upgrade Required`; validation used the configured OneBot WebSocket.
- Local credentials are in ignored `.napcat.local.env`; no credential was committed.
