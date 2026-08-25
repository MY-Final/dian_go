---
title: "群聊消息接收开启"
source: "https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_receive.html"
source_last_updated: "7/21/2026, 4:27:59 PM"
---
> **官方原文：** [https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_receive.html](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_receive.html)

# 群聊消息接收开启

群管理员在机器人资料页操作开启通知时触发。

## 事件

| 字段 | 值 |
| --- | --- |
| 事件名 | GROUP_MSG_RECEIVE |
| Intent | GROUP_AND_C2C_EVENT (1<<25) |

### 事件体

| 名称 | 类型 | 描述 |
| --- | --- | --- |
| timestamp | integer | 操作时间戳（Unix 秒） |
| group_openid | string | 群 OpenID |
| op_member_openid | string | 操作群成员 OpenID |

### 事件示例

**群消息接收开启**

```
{
  "timestamp": 1784276800,
  "group_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4",
  "op_member_openid": "A1B2C3D4E5F6A1B2C3D4E5F6A1B2C3D4"
}
```
