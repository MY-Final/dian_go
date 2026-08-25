# 互动按钮回调超时故障记录

## 基本信息

- 发现日期：2026-08-25
- 影响范围：`INTERACTION_CREATE` 的 type 11 消息按钮和 type 12 快捷菜单回调
- 典型表现：按钮点击事件已进入机器人，后续消息也发送成功，但 QQ 客户端按钮持续转圈，最后显示“请求超时”。

## 现象

禁言列表中的“刷新列表”或“返回面板”按钮被点击后，机器人能够发送新的列表或面板消息，但原按钮没有及时结束 loading 状态。

这说明业务处理和普通消息发送链路是通的，失败的是 QQ 互动确认请求，而不是按钮事件本身没有到达。

## 根因

QQ Gateway 的事件 ID 位于事件数据 `d.id` 中：

```json
{
  "op": 0,
  "t": "INTERACTION_CREATE",
  "d": {
    "id": "interaction-id",
    "type": 11,
    "data": {
      "resolved": {
        "button_data": "votemute:v1:mutes:0"
      }
    }
  }
}
```

旧实现只读取了 WebSocket 外层 `payload.id`。真实 Gateway 事件的外层没有这个 ID，因此互动事件被标准化为 `ID == ""`，确认请求最终变成：

```text
PUT /interactions/
```

QQ 没有收到有效的 `PUT /interactions/{interaction_id}`，客户端于是等到超时。禁言插件的后续消息发送在异步任务中独立执行，所以会出现“新面板已发出，但按钮仍然超时”的错觉。

## 修复

- `internal/qq/normalize` 从 `d.id` 提取互动 ID。
- `pkg/qqbot.Bot.normalize` 使用标准化后的 ID，并兼容旧代理将 ID 放在外层 payload 的情况。
- `services.Respond` 在 ID 为空时直接返回明确错误，避免请求错误 URL。
- 禁言插件对过期、非法和不支持的互动返回明确失败码，不再静默忽略。

## 回归测试

- 标准化测试使用真实的 `d.id` 事件结构。
- Gateway 到互动确认的集成测试验证请求路径为 `/interactions/interaction-id`。
- 禁言插件测试覆盖旧按钮、非法按钮和 type 12 互动的终止响应。

验证命令：

```powershell
go test ./...
go vet ./...
git diff --check
```

## 排查要点

遇到同类问题时，先检查以下三项：

1. `INTERACTION_CREATE` 的 `d.id` 是否被保留到公共 `InteractionEvent.ID`。
2. 确认请求是否为 `PUT /interactions/{真实 ID}`，而不是 `/interactions/`。
3. 确认响应发生在 QQ 要求的有效时间内，并且同一个互动 ID 只响应一次。

普通消息的事件 ID、互动事件的 `d.id` 和按钮的 `button_data` 是三个不同字段，不应混用。
