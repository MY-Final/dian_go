# dian_go Architecture

`dian_go` is a backend-only QQ Bot framework. The Gateway receives QQ events and the OpenAPI client performs actions; plugins only use normalized events and typed services.

## Basic flow

```text
Gateway -> Payload -> normalization -> ordered dispatcher -> plugin handler -> service -> OpenAPI
```

The same conversation is serialized by `conversation.Type + conversation.ID`; independent conversations are processed concurrently. Handler errors are logged and isolated.

## Configuration

Copy `config.example.yaml` to `config.yaml`, or provide `QQBOT_CONFIG`. `QQBOT_APP_ID`, `QQBOT_CLIENT_SECRET`, `QQBOT_API_BASE_URL`, `QQBOT_GATEWAY_URL`, and `QQBOT_INTENTS` override matching values.

The default intent is `GROUP_AND_C2C_EVENT`, which includes group @ messages and C2C messages. Receiving every group message requires the matching platform capability and is not enabled by default.

Group join requests require the bot to be a group administrator. Mute and approval APIs also require administrator permission; the framework returns QQ permission errors to the calling plugin. Group member events require `GROUP_MEMBER_EVENT` to be included in `intents`.

## Plugin registration

Plugins are compiled into the process:

```go
bot.Register(myplugin.New())
```

`PluginContext` exposes event registration, message reply/send, typed group administration services, in-memory storage, and structured logging. Plugins do not import internal QQ protocol packages.

An `Agent` can be added by a future plugin through `AgentRequest`; the core does not select an external model or persist conversation history.

## Manual acceptance

Run `go run ./cmd/qqbot -config config.yaml` with a test bot credential. After the Gateway reaches READY, @ the bot in a group or send a C2C message containing exactly `ping`; the pingpong plugin replies `pong`.

Run `go test ./...` before deployment. The current test suite uses local HTTP and WebSocket fixtures and does not require QQ credentials.
