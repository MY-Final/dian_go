# QQ 机器人 API v2 文档目录

> 本目录按官方页面路径汇总 **189 个** API v2 页面。若需按文件名检索或查看每页官方来源，请参阅 [README.md](README.md)。

## 快速入口

- [开发文档首页](index.md)
- [起步指南](dev-prepare/getting-started.md)
- [自动生成的接口与事件参考](#自动生成的接口与事件参考)
- [服务端接口](#服务端接口)
- [变更记录](changelog.md)

- [变更记录](changelog.md)
- [启动接入](index.md)

## 自动生成的接口与事件参考

- [接口文档索引](autogen/index.md)

### api

- [互动事件响应](autogen/api/interactions_interaction_id.put.md)
- [修改入群自动审批策略](autogen/api/v2_groups_join_approval_strategy_strategy_id.patch.md)
- [修改入群自动审批策略的白名单号码](autogen/api/v2_groups_join_approval_strategy_strategy_id_whitelist_users.post.md)
- [修改全局自定义菜单](autogen/api/v2_menu.put.md)
- [修改子频道](autogen/api/channels_channel_id.patch.md)
- [修改指令面板](autogen/api/v2_panels_panel_id.put.md)
- [修改指令面板关联对象](autogen/api/v2_panels_panel_id_target.put.md)
- [入群申请列表拉取](autogen/api/v2_groups_group_openid_join_request_list.get.md)
- [入群申请审批](autogen/api/v2_groups_group_openid_approval_join_request_member_openid.post.md)
- [创建入群自动审批策略](autogen/api/v2_groups_join_approval_strategy.post.md)
- [创建子频道](autogen/api/guilds_guild_id_channels.post.md)
- [创建指令面板](autogen/api/v2_panels.post.md)
- [删除入群自动审批策略](autogen/api/v2_groups_join_approval_strategy_strategy_id.delete.md)
- [删除子频道](autogen/api/channels_channel_id.delete.md)
- [删除指令面板](autogen/api/v2_panels_panel_id.delete.md)
- [单聊分片上传完成](autogen/api/v2_users_user_id_upload_part_finish.post.md)
- [单聊富媒体上传](autogen/api/v2_users_user_openid_files.post.md)
- [单聊富媒体预上传](autogen/api/v2_users_user_id_upload_prepare.post.md)
- [发送单聊消息](autogen/api/v2_users_user_openid_messages.post.md)
- [发送群聊消息](autogen/api/v2_groups_group_openid_messages.post.md)
- [执行入群自动审批策略](autogen/api/v2_groups_join_approval_strategy_strategy_id_execute.post.md)
- [撤回单聊消息](autogen/api/v2_users_user_openid_messages_message_id.delete.md)
- [撤回群聊消息](autogen/api/v2_groups_group_openid_messages_message_id.delete.md)
- [查询入群自动审批策略列表](autogen/api/v2_groups_join_approval_strategy.get.md)
- [查询全局自定义菜单](autogen/api/v2_menu.get.md)
- [查询指令面板列表](autogen/api/v2_panels.get.md)
- [查询指令面板详情](autogen/api/v2_panels_panel_id.get.md)
- [查询群禁言状态](autogen/api/v2_groups_group_openid_restrict_chat_setting.get.md)
- [流式发送单聊消息](autogen/api/v2_users_user_openid_stream_messages.post.md)
- [生成分享链接](autogen/api/v2_generate_url_link.post.md)
- [群聊分片上传完成](autogen/api/v2_groups_group_id_upload_part_finish.post.md)
- [群聊富媒体上传](autogen/api/v2_groups_group_openid_files.post.md)
- [群聊富媒体预上传](autogen/api/v2_groups_group_id_upload_prepare.post.md)
- [获取子频道列表](autogen/api/guilds_guild_id_channels.get.md)
- [获取子频道详情](autogen/api/channels_channel_id.get.md)
- [获取机器人加入的频道列表](autogen/api/users_me_guilds.get.md)
- [获取机器人群内状态](autogen/api/v2_groups_group_openid_bot_state.get.md)
- [获取机器人详情](autogen/api/users_me.get.md)
- [获取群基本信息](autogen/api/v2_groups_group_openid_info.get.md)
- [获取通用 WSS 接入点](autogen/api/gateway.get.md)
- [获取频道详情](autogen/api/guilds_guild_id.get.md)
- [设置群成员禁言](autogen/api/v2_groups_group_openid_restrict_chat_setting.post.md)

### event

- [互动事件](autogen/event/interaction_create.md)
- [单聊消息事件](autogen/event/c2c_message_create.md)
- [单聊消息接收关闭](autogen/event/c2c_msg_reject.md)
- [单聊消息接收开启](autogen/event/c2c_msg_receive.md)
- [子频道创建](autogen/event/channel_create.md)
- [子频道删除](autogen/event/channel_delete.md)
- [子频道更新](autogen/event/channel_update.md)
- [机器人加入群聊](autogen/event/group_add_robot.md)
- [机器人退出群聊](autogen/event/group_del_robot.md)
- [用户删除好友](autogen/event/friend_del.md)
- [用户添加好友](autogen/event/friend_add.md)
- [用户申请加群事件](autogen/event/group_join_request.md)
- [群@机器人消息](autogen/event/group_at_message_create.md)
- [群成员加入](autogen/event/group_member_add.md)
- [群成员退出](autogen/event/group_member_remove.md)
- [群消息（全量模式）](autogen/event/group_message_create.md)
- [群聊消息接收关闭](autogen/event/group_msg_reject.md)
- [群聊消息接收开启](autogen/event/group_msg_receive.md)
- [订阅消息授权状态变更](autogen/event/subscribe_message_status.md)
- [频道创建](autogen/event/guild_create.md)
- [频道更新](autogen/event/guild_update.md)
- [频道解散](autogen/event/guild_delete.md)

## 起步指南

- [API 调用指南](dev-prepare/api-call-guide.md)
- [启动接入](dev-prepare/getting-started.md)
- [获取访问凭证](dev-prepare/access-token.md)

### error trace

- [WebSocket](dev-prepare/error-trace/websocket.md)
- [错误与调试](dev-prepare/error-trace/index.md)

### event emit

- [WebSocket 方式](dev-prepare/event-emit/websocket.md)
- [Webhook 方式](dev-prepare/event-emit/webhook.md)
- [通用数据结构](dev-prepare/event-emit/payload.md)

### interface framework

- [opcode](dev-prepare/interface-framework/opcode.md)
- [事件订阅与通知](dev-prepare/interface-framework/event-emit.md)
- [使用 Websocket 接入](dev-prepare/interface-framework/reference.md)
- [安全和授权](dev-prepare/interface-framework/sign.md)
- [接口调用与鉴权](dev-prepare/interface-framework/api-use.md)
- [接口通信基础框架](dev-prepare/interface-framework/index.md)

## gateway


### error

- [websocket 错误](gateway/error/error.md)

#### data

- [业务报错返回的数据信息(Data)](gateway/error/data/model.md)

### message

- [启动接入](gateway/message/model.md)

## openapi


### emoji

- [表情对象](openapi/emoji/model.md)

### error

- [错误与调试](openapi/error/error.md)

#### data

- [业务报错返回的数据信息(Data)](openapi/error/data/model.md)

### guild

- [启动接入](openapi/guild/model.md)
- [启动接入](openapi/guild/role_model.md)

### member

- [删除频道成员](openapi/member/delete_member.md)
- [成员对象(Member)](openapi/member/model.md)
- [获取成员详情](openapi/member/get_member.md)
- [获取频道成员列表](openapi/member/get_members.md)

### reaction

- [表情表态对象](openapi/reaction/model.md)

### user

- [用户对象(User)](openapi/user/model.md)
- [获取用户详情](openapi/user/me.md)
- [获取用户频道列表](openapi/user/guilds.md)

### wss

- [获取带分片 WSS 接入点](openapi/wss/shard_url_get.md)
- [获取通用 WSS 接入点](openapi/wss/url_get.md)

## 服务端接口


### channel

- [频道模块](server-inter/channel/index.md)

#### api permissions

- [发送机器人在频道接口权限的授权链接](server-inter/channel/api_permissions/post_api_permission_demand.md)
- [接口权限对象](server-inter/channel/api_permissions/model.md)
- [获取机器人在频道可用权限列表](server-inter/channel/api_permissions/get_guild_api_permission.md)
- [频道模块](server-inter/channel/api_permissions/index.md)

#### content

- [频道模块](server-inter/channel/content/index.md)

##### announces

- [公告对象(Announces)](server-inter/channel/content/announces/model.md)
- [创建子频道公告（2022年3月15日后废弃）](server-inter/channel/content/announces/post_channel_announces.md)
- [创建频道公告](server-inter/channel/content/announces/post_guild_announces.md)
- [删除子频道公告（2022年3月15日后废弃）](server-inter/channel/content/announces/delete_channel_announces.md)
- [删除频道公告](server-inter/channel/content/announces/delete_guild_announces.md)

##### audio

- [机器人上麦](server-inter/channel/content/audio/put_mic.md)
- [机器人下麦](server-inter/channel/content/audio/delete_mic.md)
- [语音对象](server-inter/channel/content/audio/model.md)
- [音频控制](server-inter/channel/content/audio/audio_control.md)

##### forum

- [删除帖子](server-inter/channel/content/forum/delete_thread.md)
- [发表帖子](server-inter/channel/content/forum/put_thread.md)
- [开放论坛事件对象(OpenForumEvent)](server-inter/channel/content/forum/open_forum.md)
- [获取帖子列表](server-inter/channel/content/forum/get_threads_list.md)
- [获取帖子详情](server-inter/channel/content/forum/get_thread.md)
- [论坛事件对象(ForumEvent)](server-inter/channel/content/forum/forum.md)
- [论坛对象(forum)](server-inter/channel/content/forum/model.md)

##### pins

- [删除精华消息](server-inter/channel/content/pins/delete_pins_message.md)
- [添加精华消息](server-inter/channel/content/pins/put_pins_message.md)
- [精华消息对象(PinsMessage)](server-inter/channel/content/pins/model.md)
- [获取精华消息](server-inter/channel/content/pins/get_pins_message.md)

##### schedule

- [修改日程](server-inter/channel/content/schedule/patch_schedule.md)
- [创建日程](server-inter/channel/content/schedule/post_schedule.md)
- [删除日程](server-inter/channel/content/schedule/delete_schedule.md)
- [日程对象(Schedule)](server-inter/channel/content/schedule/model.md)
- [获取日程详情](server-inter/channel/content/schedule/get_schedule.md)
- [获取频道日程列表](server-inter/channel/content/schedule/get_schedules.md)

#### manage

- [频道模块](server-inter/channel/manage/index.md)

##### channel

- [子频道对象(Channel)](server-inter/channel/manage/channel/model.md)

##### guild

- [频道对象(Guild)](server-inter/channel/manage/guild/model.md)

##### user

- [用户对象(User)](server-inter/channel/manage/user/model.md)

#### message

- [内嵌格式](server-inter/channel/message/format.md)
- [发送子频道消息](server-inter/channel/message/send.md)
- [撤回子频道消息](server-inter/channel/message/recall.md)
- [频道消息事件](server-inter/channel/message/event.md)
- [频道私信](server-inter/channel/message/dms.md)

#### miniapp

- [开放数据域加密](server-inter/channel/miniapp/opendata.md)
- [获取频道和当前人信息](server-inter/channel/miniapp/interface.md)
- [频道模块](server-inter/channel/miniapp/index.md)

#### role

- [获取子频道在线成员数](server-inter/channel/role/get_online_nums.md)
- [音视频/直播子频道成员进出事件](server-inter/channel/role/audio_or_live_channel_member.md)
- [频道成员事件](server-inter/channel/role/guild_member.md)
- [频道模块](server-inter/channel/role/index.md)

##### member

- [删除频道成员](server-inter/channel/role/member/delete_member.md)
- [成员对象(Member)](server-inter/channel/role/member/model.md)
- [获取频道成员列表](server-inter/channel/role/member/get_members.md)
- [获取频道成员详情](server-inter/channel/role/member/get_member.md)
- [获取频道身份组成员列表](server-inter/channel/role/member/get_role_members.md)
- [频道身份组对象(Role)](server-inter/channel/role/member/role_model.md)

#### role group

- [修改频道身份组](server-inter/channel/role-group/patch_guild_role.md)
- [创建频道身份组](server-inter/channel/role-group/post_guild_role.md)
- [创建频道身份组成员](server-inter/channel/role-group/put_guild_member_role.md)
- [删除频道身份组](server-inter/channel/role-group/delete_guild_role.md)
- [删除频道身份组成员](server-inter/channel/role-group/delete_guild_member_role.md)
- [获取频道身份组列表](server-inter/channel/role-group/get_guild_roles.md)
- [频道模块](server-inter/channel/role-group/index.md)

##### channel permissions

- [修改子频道用户权限](server-inter/channel/role-group/channel_permissions/put_channel_permissions.md)
- [修改子频道身份组权限](server-inter/channel/role-group/channel_permissions/put_channel_roles_permissions.md)
- [子频道权限对象(ChannelPermissions)](server-inter/channel/role-group/channel_permissions/model.md)
- [获取子频道用户权限](server-inter/channel/role-group/channel_permissions/get_channel_permissions.md)
- [获取子频道身份组权限](server-inter/channel/role-group/channel_permissions/get_channel_roles_permissions.md)

#### speak

- [频道全员禁言](server-inter/channel/speak/patch_guild_mute.md)
- [频道批量成员禁言](server-inter/channel/speak/patch_guild_mute_multi_member.md)
- [频道指定成员禁言](server-inter/channel/speak/patch_guild_member_mute.md)
- [频道模块](server-inter/channel/speak/index.md)

##### setting

- [获取频道消息频率的设置详情](server-inter/channel/speak/setting/message_setting.md)
- [频道消息频率设置对象 (MessageSetting)](server-inter/channel/speak/setting/model.md)

### group

- [群组模块](server-inter/group/index.md)

#### manage

- [群管理](server-inter/group/manage/index.md)

### menu panel

- [自定义菜单与指令面板](server-inter/menu-panel/index.md)

### message

- [富媒体消息概述](server-inter/message/rich-media.md)
- [消息收发概述](server-inter/message/overview.md)
- [消息相关](server-inter/message/index.md)

#### template

- [消息对象(Message)](server-inter/message/template/model.md)

#### trans

- [文本交互](server-inter/message/trans/text-chain.md)
- [消息交互概述](server-inter/message/trans/overview.md)
- [消息按钮](server-inter/message/trans/msg-btn.md)
- [表情表态](server-inter/message/trans/emoji.md)

#### type

- [Embed 消息](server-inter/message/type/embed.md)
- [Markdown 消息](server-inter/message/type/markdown.md)
- [消息类型](server-inter/message/type/overview.md)
- [结构化卡片消息](server-inter/message/type/ark.md)

### user

- [用户模块](server-inter/user/index.md)

#### manage

- [事件](server-inter/user/manage/event.md)
- [用户管理](server-inter/user/manage/index.md)
