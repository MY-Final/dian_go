---
title: "变更记录"
source: "https://bot.q.qq.com/wiki/develop/api-v2/changelog.html"
source_last_updated: "8/13/2026, 11:04:43 AM"
---
> **官方原文：** [https://bot.q.qq.com/wiki/develop/api-v2/changelog.html](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html)

# 变更记录

## 20260812

### 新增

- **自定义菜单**
  - 新增查询、修改全局自定义菜单接口。
- **指令面板**
  - 新增指令面板管理接口，支持查询列表、创建、查询详情、修改、删除及修改关联对象。

## 20260810

### 优化

- **接口调用域名统一**：所有接口调用域名统一为 `api.bot.qq.com`。

### 新增

- **群消息 / C2C 消息**
  - 发送 Markdown 消息：新增可选参数 `force_verify_image_resource`。开启后，当图片资源转存失败时，将中断消息发送并返回失败（默认关闭，保持原有行为）。
- **群管理接口**
  - 新增**群禁言管理**相关接口：
    - 查询用户禁言状态
    - 设置用户禁言
  - 新增**入群申请审批**相关接口：
    - 拉取入群申请列表
    - 审批入群请求
  - 新增**入群自动审批策略**相关接口。
- **事件**
  - 新增用户入群申请事件。
