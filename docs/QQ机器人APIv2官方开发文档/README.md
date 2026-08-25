# QQ 机器人 API v2 官方开发文档（Markdown 归档）

> 本归档由 QQ 机器人官方文档站点的公开 API v2 页面转换而成。页面正文、表格、代码块、提示信息、相对链接及嵌入图片均已尽量保留；每个文件开头标注其官方原文链接与页面更新时间。

| 项目 | 内容 |
| --- | --- |
| 官方入口 | [https://bot.q.qq.com/wiki/develop/api-v2/](https://bot.q.qq.com/wiki/develop/api-v2/) |
| 整理页数 | 189 |
| 生成时间（UTC） | 2026-08-18 14:03:00 |
| 转换失败页数 | 0 |

## 层级导航

如需按官方模块逐层浏览，请使用 [CONTENTS.md](CONTENTS.md)。

## 文件目录

下表按文件路径列出本归档内全部已转换页面。可直接点击进入对应 Markdown 文件。

| 文件 | 页面标题 | 官方原文 |
| --- | --- | --- |
| [autogen/api/channels_channel_id.delete.md](autogen/api/channels_channel_id.delete.md) | 删除子频道 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.delete.html) |
| [autogen/api/channels_channel_id.get.md](autogen/api/channels_channel_id.get.md) | 获取子频道详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.get.html) |
| [autogen/api/channels_channel_id.patch.md](autogen/api/channels_channel_id.patch.md) | 修改子频道 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/channels_channel_id.patch.html) |
| [autogen/api/gateway.get.md](autogen/api/gateway.get.md) | 获取通用 WSS 接入点 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/gateway.get.html) |
| [autogen/api/guilds_guild_id.get.md](autogen/api/guilds_guild_id.get.md) | 获取频道详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id.get.html) |
| [autogen/api/guilds_guild_id_channels.get.md](autogen/api/guilds_guild_id_channels.get.md) | 获取子频道列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id_channels.get.html) |
| [autogen/api/guilds_guild_id_channels.post.md](autogen/api/guilds_guild_id_channels.post.md) | 创建子频道 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/guilds_guild_id_channels.post.html) |
| [autogen/api/interactions_interaction_id.put.md](autogen/api/interactions_interaction_id.put.md) | 互动事件响应 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/interactions_interaction_id.put.html) |
| [autogen/api/users_me.get.md](autogen/api/users_me.get.md) | 获取机器人详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/users_me.get.html) |
| [autogen/api/users_me_guilds.get.md](autogen/api/users_me_guilds.get.md) | 获取机器人加入的频道列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/users_me_guilds.get.html) |
| [autogen/api/v2_generate_url_link.post.md](autogen/api/v2_generate_url_link.post.md) | 生成分享链接 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_generate_url_link.post.html) |
| [autogen/api/v2_groups_group_id_upload_part_finish.post.md](autogen/api/v2_groups_group_id_upload_part_finish.post.md) | 群聊分片上传完成 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_id_upload_part_finish.post.html) |
| [autogen/api/v2_groups_group_id_upload_prepare.post.md](autogen/api/v2_groups_group_id_upload_prepare.post.md) | 群聊富媒体预上传 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_id_upload_prepare.post.html) |
| [autogen/api/v2_groups_group_openid_approval_join_request_member_openid.post.md](autogen/api/v2_groups_group_openid_approval_join_request_member_openid.post.md) | 入群申请审批 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_approval_join_request_member_openid.post.html) |
| [autogen/api/v2_groups_group_openid_bot_state.get.md](autogen/api/v2_groups_group_openid_bot_state.get.md) | 获取机器人群内状态 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_bot_state.get.html) |
| [autogen/api/v2_groups_group_openid_files.post.md](autogen/api/v2_groups_group_openid_files.post.md) | 群聊富媒体上传 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_files.post.html) |
| [autogen/api/v2_groups_group_openid_info.get.md](autogen/api/v2_groups_group_openid_info.get.md) | 获取群基本信息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_info.get.html) |
| [autogen/api/v2_groups_group_openid_join_request_list.get.md](autogen/api/v2_groups_group_openid_join_request_list.get.md) | 入群申请列表拉取 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_join_request_list.get.html) |
| [autogen/api/v2_groups_group_openid_messages.post.md](autogen/api/v2_groups_group_openid_messages.post.md) | 发送群聊消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html) |
| [autogen/api/v2_groups_group_openid_messages_message_id.delete.md](autogen/api/v2_groups_group_openid_messages_message_id.delete.md) | 撤回群聊消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages_message_id.delete.html) |
| [autogen/api/v2_groups_group_openid_restrict_chat_setting.get.md](autogen/api/v2_groups_group_openid_restrict_chat_setting.get.md) | 查询群禁言状态 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_restrict_chat_setting.get.html) |
| [autogen/api/v2_groups_group_openid_restrict_chat_setting.post.md](autogen/api/v2_groups_group_openid_restrict_chat_setting.post.md) | 设置群成员禁言 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_restrict_chat_setting.post.html) |
| [autogen/api/v2_groups_join_approval_strategy.get.md](autogen/api/v2_groups_join_approval_strategy.get.md) | 查询入群自动审批策略列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy.get.html) |
| [autogen/api/v2_groups_join_approval_strategy.post.md](autogen/api/v2_groups_join_approval_strategy.post.md) | 创建入群自动审批策略 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy.post.html) |
| [autogen/api/v2_groups_join_approval_strategy_strategy_id.delete.md](autogen/api/v2_groups_join_approval_strategy_strategy_id.delete.md) | 删除入群自动审批策略 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id.delete.html) |
| [autogen/api/v2_groups_join_approval_strategy_strategy_id.patch.md](autogen/api/v2_groups_join_approval_strategy_strategy_id.patch.md) | 修改入群自动审批策略 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id.patch.html) |
| [autogen/api/v2_groups_join_approval_strategy_strategy_id_execute.post.md](autogen/api/v2_groups_join_approval_strategy_strategy_id_execute.post.md) | 执行入群自动审批策略 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id_execute.post.html) |
| [autogen/api/v2_groups_join_approval_strategy_strategy_id_whitelist_users.post.md](autogen/api/v2_groups_join_approval_strategy_strategy_id_whitelist_users.post.md) | 修改入群自动审批策略的白名单号码 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_join_approval_strategy_strategy_id_whitelist_users.post.html) |
| [autogen/api/v2_menu.get.md](autogen/api/v2_menu.get.md) | 查询全局自定义菜单 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_menu.get.html) |
| [autogen/api/v2_menu.put.md](autogen/api/v2_menu.put.md) | 修改全局自定义菜单 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_menu.put.html) |
| [autogen/api/v2_panels.get.md](autogen/api/v2_panels.get.md) | 查询指令面板列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels.get.html) |
| [autogen/api/v2_panels.post.md](autogen/api/v2_panels.post.md) | 创建指令面板 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels.post.html) |
| [autogen/api/v2_panels_panel_id.delete.md](autogen/api/v2_panels_panel_id.delete.md) | 删除指令面板 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.delete.html) |
| [autogen/api/v2_panels_panel_id.get.md](autogen/api/v2_panels_panel_id.get.md) | 查询指令面板详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.get.html) |
| [autogen/api/v2_panels_panel_id.put.md](autogen/api/v2_panels_panel_id.put.md) | 修改指令面板 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id.put.html) |
| [autogen/api/v2_panels_panel_id_target.put.md](autogen/api/v2_panels_panel_id_target.put.md) | 修改指令面板关联对象 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_panels_panel_id_target.put.html) |
| [autogen/api/v2_users_user_id_upload_part_finish.post.md](autogen/api/v2_users_user_id_upload_part_finish.post.md) | 单聊分片上传完成 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_id_upload_part_finish.post.html) |
| [autogen/api/v2_users_user_id_upload_prepare.post.md](autogen/api/v2_users_user_id_upload_prepare.post.md) | 单聊富媒体预上传 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_id_upload_prepare.post.html) |
| [autogen/api/v2_users_user_openid_files.post.md](autogen/api/v2_users_user_openid_files.post.md) | 单聊富媒体上传 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_files.post.html) |
| [autogen/api/v2_users_user_openid_messages.post.md](autogen/api/v2_users_user_openid_messages.post.md) | 发送单聊消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html) |
| [autogen/api/v2_users_user_openid_messages_message_id.delete.md](autogen/api/v2_users_user_openid_messages_message_id.delete.md) | 撤回单聊消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages_message_id.delete.html) |
| [autogen/api/v2_users_user_openid_stream_messages.post.md](autogen/api/v2_users_user_openid_stream_messages.post.md) | 流式发送单聊消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_stream_messages.post.html) |
| [autogen/event/c2c_message_create.md](autogen/event/c2c_message_create.md) | 单聊消息事件 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_message_create.html) |
| [autogen/event/c2c_msg_receive.md](autogen/event/c2c_msg_receive.md) | 单聊消息接收开启 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_msg_receive.html) |
| [autogen/event/c2c_msg_reject.md](autogen/event/c2c_msg_reject.md) | 单聊消息接收关闭 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_msg_reject.html) |
| [autogen/event/channel_create.md](autogen/event/channel_create.md) | 子频道创建 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_create.html) |
| [autogen/event/channel_delete.md](autogen/event/channel_delete.md) | 子频道删除 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_delete.html) |
| [autogen/event/channel_update.md](autogen/event/channel_update.md) | 子频道更新 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/channel_update.html) |
| [autogen/event/friend_add.md](autogen/event/friend_add.md) | 用户添加好友 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/friend_add.html) |
| [autogen/event/friend_del.md](autogen/event/friend_del.md) | 用户删除好友 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/friend_del.html) |
| [autogen/event/group_add_robot.md](autogen/event/group_add_robot.md) | 机器人加入群聊 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_add_robot.html) |
| [autogen/event/group_at_message_create.md](autogen/event/group_at_message_create.md) | 群@机器人消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_at_message_create.html) |
| [autogen/event/group_del_robot.md](autogen/event/group_del_robot.md) | 机器人退出群聊 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_del_robot.html) |
| [autogen/event/group_join_request.md](autogen/event/group_join_request.md) | 用户申请加群事件 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_join_request.html) |
| [autogen/event/group_member_add.md](autogen/event/group_member_add.md) | 群成员加入 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_add.html) |
| [autogen/event/group_member_remove.md](autogen/event/group_member_remove.md) | 群成员退出 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_member_remove.html) |
| [autogen/event/group_message_create.md](autogen/event/group_message_create.md) | 群消息（全量模式） | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_message_create.html) |
| [autogen/event/group_msg_receive.md](autogen/event/group_msg_receive.md) | 群聊消息接收开启 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_receive.html) |
| [autogen/event/group_msg_reject.md](autogen/event/group_msg_reject.md) | 群聊消息接收关闭 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_msg_reject.html) |
| [autogen/event/guild_create.md](autogen/event/guild_create.md) | 频道创建 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_create.html) |
| [autogen/event/guild_delete.md](autogen/event/guild_delete.md) | 频道解散 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_delete.html) |
| [autogen/event/guild_update.md](autogen/event/guild_update.md) | 频道更新 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/guild_update.html) |
| [autogen/event/interaction_create.md](autogen/event/interaction_create.md) | 互动事件 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/interaction_create.html) |
| [autogen/event/subscribe_message_status.md](autogen/event/subscribe_message_status.md) | 订阅消息授权状态变更 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/subscribe_message_status.html) |
| [autogen/index.md](autogen/index.md) | 接口文档索引 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/autogen/) |
| [changelog.md](changelog.md) | 变更记录 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html) |
| [dev-prepare/access-token.md](dev-prepare/access-token.md) | 获取访问凭证 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/access-token.html) |
| [dev-prepare/api-call-guide.md](dev-prepare/api-call-guide.md) | API 调用指南 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/api-call-guide.html) |
| [dev-prepare/error-trace/index.md](dev-prepare/error-trace/index.md) | 错误与调试 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/error-trace/) |
| [dev-prepare/error-trace/websocket.md](dev-prepare/error-trace/websocket.md) | WebSocket | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/error-trace/websocket.html) |
| [dev-prepare/event-emit/payload.md](dev-prepare/event-emit/payload.md) | 通用数据结构 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/event-emit/payload.html) |
| [dev-prepare/event-emit/webhook.md](dev-prepare/event-emit/webhook.md) | Webhook 方式 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/event-emit/webhook.html) |
| [dev-prepare/event-emit/websocket.md](dev-prepare/event-emit/websocket.md) | WebSocket 方式 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/event-emit/websocket.html) |
| [dev-prepare/getting-started.md](dev-prepare/getting-started.md) | 启动接入 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/getting-started.html) |
| [dev-prepare/interface-framework/api-use.md](dev-prepare/interface-framework/api-use.md) | 接口调用与鉴权 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/api-use.html) |
| [dev-prepare/interface-framework/event-emit.md](dev-prepare/interface-framework/event-emit.md) | 事件订阅与通知 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/event-emit.html) |
| [dev-prepare/interface-framework/index.md](dev-prepare/interface-framework/index.md) | 接口通信基础框架 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/) |
| [dev-prepare/interface-framework/opcode.md](dev-prepare/interface-framework/opcode.md) | opcode | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/opcode.html) |
| [dev-prepare/interface-framework/reference.md](dev-prepare/interface-framework/reference.md) | 使用 Websocket 接入 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/reference.html) |
| [dev-prepare/interface-framework/sign.md](dev-prepare/interface-framework/sign.md) | 安全和授权 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/sign.html) |
| [gateway/error/data/model.md](gateway/error/data/model.md) | 业务报错返回的数据信息(Data) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/gateway/error/data/model.html) |
| [gateway/error/error.md](gateway/error/error.md) | websocket 错误 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/gateway/error/error.html) |
| [gateway/message/model.md](gateway/message/model.md) | 启动接入 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/gateway/message/model.html) |
| [index.md](index.md) | 启动接入 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/) |
| [openapi/emoji/model.md](openapi/emoji/model.md) | 表情对象 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/emoji/model.html) |
| [openapi/error/data/model.md](openapi/error/data/model.md) | 业务报错返回的数据信息(Data) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/data/model.html) |
| [openapi/error/error.md](openapi/error/error.md) | 错误与调试 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/error/error.html) |
| [openapi/guild/model.md](openapi/guild/model.md) | 启动接入 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/guild/model.html) |
| [openapi/guild/role_model.md](openapi/guild/role_model.md) | 启动接入 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/guild/role_model.html) |
| [openapi/member/delete_member.md](openapi/member/delete_member.md) | 删除频道成员 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/delete_member.html) |
| [openapi/member/get_member.md](openapi/member/get_member.md) | 获取成员详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/get_member.html) |
| [openapi/member/get_members.md](openapi/member/get_members.md) | 获取频道成员列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/get_members.html) |
| [openapi/member/model.md](openapi/member/model.md) | 成员对象(Member) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/member/model.html) |
| [openapi/reaction/model.md](openapi/reaction/model.md) | 表情表态对象 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/reaction/model.html) |
| [openapi/user/guilds.md](openapi/user/guilds.md) | 获取用户频道列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/user/guilds.html) |
| [openapi/user/me.md](openapi/user/me.md) | 获取用户详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/user/me.html) |
| [openapi/user/model.md](openapi/user/model.md) | 用户对象(User) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/user/model.html) |
| [openapi/wss/shard_url_get.md](openapi/wss/shard_url_get.md) | 获取带分片 WSS 接入点 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/shard_url_get.html) |
| [openapi/wss/url_get.md](openapi/wss/url_get.md) | 获取通用 WSS 接入点 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/openapi/wss/url_get.html) |
| [server-inter/channel/api_permissions/get_guild_api_permission.md](server-inter/channel/api_permissions/get_guild_api_permission.md) | 获取机器人在频道可用权限列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/get_guild_api_permission.html) |
| [server-inter/channel/api_permissions/index.md](server-inter/channel/api_permissions/index.md) | 频道模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/) |
| [server-inter/channel/api_permissions/model.md](server-inter/channel/api_permissions/model.md) | 接口权限对象 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/model.html) |
| [server-inter/channel/api_permissions/post_api_permission_demand.md](server-inter/channel/api_permissions/post_api_permission_demand.md) | 发送机器人在频道接口权限的授权链接 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/api_permissions/post_api_permission_demand.html) |
| [server-inter/channel/content/announces/delete_channel_announces.md](server-inter/channel/content/announces/delete_channel_announces.md) | 删除子频道公告（2022年3月15日后废弃） | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/delete_channel_announces.html) |
| [server-inter/channel/content/announces/delete_guild_announces.md](server-inter/channel/content/announces/delete_guild_announces.md) | 删除频道公告 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/delete_guild_announces.html) |
| [server-inter/channel/content/announces/model.md](server-inter/channel/content/announces/model.md) | 公告对象(Announces) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/model.html) |
| [server-inter/channel/content/announces/post_channel_announces.md](server-inter/channel/content/announces/post_channel_announces.md) | 创建子频道公告（2022年3月15日后废弃） | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/post_channel_announces.html) |
| [server-inter/channel/content/announces/post_guild_announces.md](server-inter/channel/content/announces/post_guild_announces.md) | 创建频道公告 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/announces/post_guild_announces.html) |
| [server-inter/channel/content/audio/audio_control.md](server-inter/channel/content/audio/audio_control.md) | 音频控制 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/audio_control.html) |
| [server-inter/channel/content/audio/delete_mic.md](server-inter/channel/content/audio/delete_mic.md) | 机器人下麦 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/delete_mic.html) |
| [server-inter/channel/content/audio/model.md](server-inter/channel/content/audio/model.md) | 语音对象 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/model.html) |
| [server-inter/channel/content/audio/put_mic.md](server-inter/channel/content/audio/put_mic.md) | 机器人上麦 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/audio/put_mic.html) |
| [server-inter/channel/content/forum/delete_thread.md](server-inter/channel/content/forum/delete_thread.md) | 删除帖子 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/delete_thread.html) |
| [server-inter/channel/content/forum/forum.md](server-inter/channel/content/forum/forum.md) | 论坛事件对象(ForumEvent) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/forum.html) |
| [server-inter/channel/content/forum/get_thread.md](server-inter/channel/content/forum/get_thread.md) | 获取帖子详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/get_thread.html) |
| [server-inter/channel/content/forum/get_threads_list.md](server-inter/channel/content/forum/get_threads_list.md) | 获取帖子列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/get_threads_list.html) |
| [server-inter/channel/content/forum/model.md](server-inter/channel/content/forum/model.md) | 论坛对象(forum) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/model.html) |
| [server-inter/channel/content/forum/open_forum.md](server-inter/channel/content/forum/open_forum.md) | 开放论坛事件对象(OpenForumEvent) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/open_forum.html) |
| [server-inter/channel/content/forum/put_thread.md](server-inter/channel/content/forum/put_thread.md) | 发表帖子 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/forum/put_thread.html) |
| [server-inter/channel/content/index.md](server-inter/channel/content/index.md) | 频道模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/) |
| [server-inter/channel/content/pins/delete_pins_message.md](server-inter/channel/content/pins/delete_pins_message.md) | 删除精华消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/delete_pins_message.html) |
| [server-inter/channel/content/pins/get_pins_message.md](server-inter/channel/content/pins/get_pins_message.md) | 获取精华消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/get_pins_message.html) |
| [server-inter/channel/content/pins/model.md](server-inter/channel/content/pins/model.md) | 精华消息对象(PinsMessage) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/model.html) |
| [server-inter/channel/content/pins/put_pins_message.md](server-inter/channel/content/pins/put_pins_message.md) | 添加精华消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/pins/put_pins_message.html) |
| [server-inter/channel/content/schedule/delete_schedule.md](server-inter/channel/content/schedule/delete_schedule.md) | 删除日程 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/delete_schedule.html) |
| [server-inter/channel/content/schedule/get_schedule.md](server-inter/channel/content/schedule/get_schedule.md) | 获取日程详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/get_schedule.html) |
| [server-inter/channel/content/schedule/get_schedules.md](server-inter/channel/content/schedule/get_schedules.md) | 获取频道日程列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/get_schedules.html) |
| [server-inter/channel/content/schedule/model.md](server-inter/channel/content/schedule/model.md) | 日程对象(Schedule) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/model.html) |
| [server-inter/channel/content/schedule/patch_schedule.md](server-inter/channel/content/schedule/patch_schedule.md) | 修改日程 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/patch_schedule.html) |
| [server-inter/channel/content/schedule/post_schedule.md](server-inter/channel/content/schedule/post_schedule.md) | 创建日程 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/content/schedule/post_schedule.html) |
| [server-inter/channel/index.md](server-inter/channel/index.md) | 频道模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/) |
| [server-inter/channel/manage/channel/model.md](server-inter/channel/manage/channel/model.md) | 子频道对象(Channel) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/manage/channel/model.html) |
| [server-inter/channel/manage/guild/model.md](server-inter/channel/manage/guild/model.md) | 频道对象(Guild) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/manage/guild/model.html) |
| [server-inter/channel/manage/index.md](server-inter/channel/manage/index.md) | 频道模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/manage/) |
| [server-inter/channel/manage/user/model.md](server-inter/channel/manage/user/model.md) | 用户对象(User) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/manage/user/model.html) |
| [server-inter/channel/message/dms.md](server-inter/channel/message/dms.md) | 频道私信 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/dms.html) |
| [server-inter/channel/message/event.md](server-inter/channel/message/event.md) | 频道消息事件 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/event.html) |
| [server-inter/channel/message/format.md](server-inter/channel/message/format.md) | 内嵌格式 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/format.html) |
| [server-inter/channel/message/recall.md](server-inter/channel/message/recall.md) | 撤回子频道消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/recall.html) |
| [server-inter/channel/message/send.md](server-inter/channel/message/send.md) | 发送子频道消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/send.html) |
| [server-inter/channel/miniapp/index.md](server-inter/channel/miniapp/index.md) | 频道模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/miniapp/) |
| [server-inter/channel/miniapp/interface.md](server-inter/channel/miniapp/interface.md) | 获取频道和当前人信息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/miniapp/interface.html) |
| [server-inter/channel/miniapp/opendata.md](server-inter/channel/miniapp/opendata.md) | 开放数据域加密 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/miniapp/opendata.html) |
| [server-inter/channel/role-group/channel_permissions/get_channel_permissions.md](server-inter/channel/role-group/channel_permissions/get_channel_permissions.md) | 获取子频道用户权限 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/get_channel_permissions.html) |
| [server-inter/channel/role-group/channel_permissions/get_channel_roles_permissions.md](server-inter/channel/role-group/channel_permissions/get_channel_roles_permissions.md) | 获取子频道身份组权限 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/get_channel_roles_permissions.html) |
| [server-inter/channel/role-group/channel_permissions/model.md](server-inter/channel/role-group/channel_permissions/model.md) | 子频道权限对象(ChannelPermissions) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/model.html) |
| [server-inter/channel/role-group/channel_permissions/put_channel_permissions.md](server-inter/channel/role-group/channel_permissions/put_channel_permissions.md) | 修改子频道用户权限 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/put_channel_permissions.html) |
| [server-inter/channel/role-group/channel_permissions/put_channel_roles_permissions.md](server-inter/channel/role-group/channel_permissions/put_channel_roles_permissions.md) | 修改子频道身份组权限 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/channel_permissions/put_channel_roles_permissions.html) |
| [server-inter/channel/role-group/delete_guild_member_role.md](server-inter/channel/role-group/delete_guild_member_role.md) | 删除频道身份组成员 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/delete_guild_member_role.html) |
| [server-inter/channel/role-group/delete_guild_role.md](server-inter/channel/role-group/delete_guild_role.md) | 删除频道身份组 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/delete_guild_role.html) |
| [server-inter/channel/role-group/get_guild_roles.md](server-inter/channel/role-group/get_guild_roles.md) | 获取频道身份组列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/get_guild_roles.html) |
| [server-inter/channel/role-group/index.md](server-inter/channel/role-group/index.md) | 频道模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/) |
| [server-inter/channel/role-group/patch_guild_role.md](server-inter/channel/role-group/patch_guild_role.md) | 修改频道身份组 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/patch_guild_role.html) |
| [server-inter/channel/role-group/post_guild_role.md](server-inter/channel/role-group/post_guild_role.md) | 创建频道身份组 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/post_guild_role.html) |
| [server-inter/channel/role-group/put_guild_member_role.md](server-inter/channel/role-group/put_guild_member_role.md) | 创建频道身份组成员 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role-group/put_guild_member_role.html) |
| [server-inter/channel/role/audio_or_live_channel_member.md](server-inter/channel/role/audio_or_live_channel_member.md) | 音视频/直播子频道成员进出事件 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/audio_or_live_channel_member.html) |
| [server-inter/channel/role/get_online_nums.md](server-inter/channel/role/get_online_nums.md) | 获取子频道在线成员数 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/get_online_nums.html) |
| [server-inter/channel/role/guild_member.md](server-inter/channel/role/guild_member.md) | 频道成员事件 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/guild_member.html) |
| [server-inter/channel/role/index.md](server-inter/channel/role/index.md) | 频道模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/) |
| [server-inter/channel/role/member/delete_member.md](server-inter/channel/role/member/delete_member.md) | 删除频道成员 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/delete_member.html) |
| [server-inter/channel/role/member/get_member.md](server-inter/channel/role/member/get_member.md) | 获取频道成员详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/get_member.html) |
| [server-inter/channel/role/member/get_members.md](server-inter/channel/role/member/get_members.md) | 获取频道成员列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/get_members.html) |
| [server-inter/channel/role/member/get_role_members.md](server-inter/channel/role/member/get_role_members.md) | 获取频道身份组成员列表 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/get_role_members.html) |
| [server-inter/channel/role/member/model.md](server-inter/channel/role/member/model.md) | 成员对象(Member) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/model.html) |
| [server-inter/channel/role/member/role_model.md](server-inter/channel/role/member/role_model.md) | 频道身份组对象(Role) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/role/member/role_model.html) |
| [server-inter/channel/speak/index.md](server-inter/channel/speak/index.md) | 频道模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/) |
| [server-inter/channel/speak/patch_guild_member_mute.md](server-inter/channel/speak/patch_guild_member_mute.md) | 频道指定成员禁言 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/patch_guild_member_mute.html) |
| [server-inter/channel/speak/patch_guild_mute.md](server-inter/channel/speak/patch_guild_mute.md) | 频道全员禁言 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/patch_guild_mute.html) |
| [server-inter/channel/speak/patch_guild_mute_multi_member.md](server-inter/channel/speak/patch_guild_mute_multi_member.md) | 频道批量成员禁言 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/patch_guild_mute_multi_member.html) |
| [server-inter/channel/speak/setting/message_setting.md](server-inter/channel/speak/setting/message_setting.md) | 获取频道消息频率的设置详情 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/setting/message_setting.html) |
| [server-inter/channel/speak/setting/model.md](server-inter/channel/speak/setting/model.md) | 频道消息频率设置对象 (MessageSetting) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/speak/setting/model.html) |
| [server-inter/group/index.md](server-inter/group/index.md) | 群组模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/group/) |
| [server-inter/group/manage/index.md](server-inter/group/manage/index.md) | 群管理 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/group/manage/) |
| [server-inter/menu-panel/index.md](server-inter/menu-panel/index.md) | 自定义菜单与指令面板 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/menu-panel/) |
| [server-inter/message/index.md](server-inter/message/index.md) | 消息相关 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/) |
| [server-inter/message/overview.md](server-inter/message/overview.md) | 消息收发概述 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/overview.html) |
| [server-inter/message/rich-media.md](server-inter/message/rich-media.md) | 富媒体消息概述 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/rich-media.html) |
| [server-inter/message/template/model.md](server-inter/message/template/model.md) | 消息对象(Message) | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/template/model.html) |
| [server-inter/message/trans/emoji.md](server-inter/message/trans/emoji.md) | 表情表态 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/emoji.html) |
| [server-inter/message/trans/msg-btn.md](server-inter/message/trans/msg-btn.md) | 消息按钮 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/msg-btn.html) |
| [server-inter/message/trans/overview.md](server-inter/message/trans/overview.md) | 消息交互概述 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/overview.html) |
| [server-inter/message/trans/text-chain.md](server-inter/message/trans/text-chain.md) | 文本交互 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/trans/text-chain.html) |
| [server-inter/message/type/ark.md](server-inter/message/type/ark.md) | 结构化卡片消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/ark.html) |
| [server-inter/message/type/embed.md](server-inter/message/type/embed.md) | Embed 消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/embed.html) |
| [server-inter/message/type/markdown.md](server-inter/message/type/markdown.md) | Markdown 消息 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/markdown.html) |
| [server-inter/message/type/overview.md](server-inter/message/type/overview.md) | 消息类型 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/overview.html) |
| [server-inter/user/index.md](server-inter/user/index.md) | 用户模块 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/user/) |
| [server-inter/user/manage/event.md](server-inter/user/manage/event.md) | 事件 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/user/manage/event.html) |
| [server-inter/user/manage/index.md](server-inter/user/manage/index.md) | 用户管理 | [原文](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/user/manage/) |

## 使用说明

文档内容归 QQ 机器人官方所有。本归档仅用于离线查阅与 Markdown 格式整理；接口能力、权限、限制与更新请以官方实时页面为准。
