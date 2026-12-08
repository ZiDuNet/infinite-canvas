---
title: 接口响应约定
description: 业务接口统一响应结构与前端处理约定
---

# 接口响应约定

后端业务接口统一返回 JSON：

```json
{
  "code": 0,
  "data": {},
  "msg": "ok"
}
```

- `code`: 业务状态码，`0` 表示成功，非 `0` 表示失败。
- `data`: 业务数据。失败时通常为 `null`。
- `msg`: 响应消息。成功默认为 `ok`，失败时放错误原因。

前端请求逻辑以 `code` 判断业务是否成功。当前后端业务失败也会返回 HTTP 200，前端不要只依赖 HTTP 状态码判断结果。

接口连接失败、服务不可达、返回体不是约定 JSON 时，前端按网络或接口异常处理。

## new-api 鉴权

- `POST /api/auth/login` 在 `AUTH_MODE=newapi`、`embed` 下改为转发上游 new-api 校验，成功仍返回本项目 `{ token, user }`；失败沿用 `Fail` 结构，`msg` 为上游错误原因或 `new-api 鉴权服务响应超时`。`local` 模式下行为不变。
- `POST /api/auth/adopt` 仅 `AUTH_MODE=embed` 可用，请求体 `{ accessToken }`，用上游 `access_token` 换本项目 session，成功返回 `{ token, user }`，失败沿用 `Fail`。
- `POST /api/auth/register` 在非 `local` 模式返回 HTTP 403，并在同一响应里同时给出 `{ code: 1, data: null, msg }` 和 `{ success: false, message }` 两组字段，`message` 固定为 `registration is managed by the upstream service`。
- `GET /api/settings` 的 `auth.mode` 返回当前鉴权模式，前端据此隐藏注册入口。

## new-api 密钥代理

两个路由都要求本项目登录态（`middleware.UserAuth`，`Authorization: Bearer <本项目 JWT>`），上游 `access_token` 由服务端从 `user_upstream_tokens` 读取，前端不传。出站请求固定 5 秒超时。

- `GET /api/newapi/tokens`：代理上游 `/api/token/?p=0&size=100`，返回 `{ code: 0, data: { items: [{ id, name, maskedKey }] }, msg: "ok" }`。`id` 可能是数字或数字字符串；`maskedKey` 一定是脱敏值（上游已脱敏则原样保留，上游返回完整 key 时服务端补脱敏）。
- `POST /api/newapi/tokens/:id/key`：代理上游 `/api/token/{id}/key`，返回 `{ code: 0, data: { key: "sk-..." }, msg: "ok" }`。`id` 必须是正整数，否则 HTTP 400 + `密钥 ID 无效`。
- 上游登录态缺失或已过期时这两个路由返回 HTTP 401 + `{ code: 1, data: null, msg }`，`msg` 可能是「尚未持有 new-api 登录态，请重新登录」「new-api 登录态已过期，请重新登录」「new-api 登录态已失效，请重新登录」，前端据此提示重新登录。上游明确拒绝（401/403）时本地凭据会一并清除。
- 上游不可达或超时返回 `{ code: 1, data: null, msg: "无法连接 new-api 鉴权服务" | "new-api 鉴权服务响应超时" }`，本地凭据保留。

## AutoDL 渠道

- `POST /api/ai/autodl/workflows` 使用上述业务响应结构。请求为 `{ baseUrl, workflowId? }`，不传上游 API Key；不带工作流 ID 返回列表，带 ID 返回详情。元数据包含 `uuid`、`name`、`kind` 和详情的 `input_rules`，不返回上游内部节点映射。
- AutoDL 视频继续使用现有 `/api/v1/videos` 创建、查询及任务响应结构。
- `/api/v1/audio/speech` 是 AI 协议代理入口。AutoDL 成功时返回 `{ provider: "autodl", audio_url, mime_type }`；MiniMax 和 TokenDance MiniMax 成功时解码上游 hex，并返回所选格式的音频二进制；失败仍使用现有 `Fail` 业务结构。其他语音协议的响应保持原样。
- 现有 `/api/v1/canvas/audio-tasks` 消费 AutoDL 的上游音频 URL，返回既有任务结构，不新增结果下载或转存。

## 渠道自定传参转译

- 沿用 `/api/v1/images/generations`、`/api/v1/images/edits`、`/api/v1/audio/speech`、`/api/v1/videos` 及现有画布任务入口。命中自定义的账号请求携带 `{ model, n, _parameterTranslation: { kind, variables } }`；视频另携带面板 `seconds`，沿用现有按秒费用计算。`kind` 为 `image`、`video`、`audio`。
- `_parameterTranslation` 是系统内部负载。后端按账号或公共渠道读取保存的原文，转译后只向供应商发送配置里的方法、地址、请求头、查询参数和请求体。
- 图片 JSON 结果归一为 `{ data: [{ url }] }`；音频 URL 归一为 `{ provider: "parameter-translation", audio_url }`。配置直接返回文件时沿用二进制响应及 MIME。失败仍用现有 `Fail` 业务结构。
- 视频沿用现有任务响应，增加 `parameter_translation: true` 标记；私有查询快照和公共渠道脚本不随响应返回。创建、查询、完成和失败均进入现有任务管理，失败不重发默认请求。

## 上游会话探活

```
GET /api/newapi/validate
Authorization: Bearer <本项目 JWT>
```

用服务端保存的上游凭据调一次上游的用户信息接口，供嵌入场景在页面加载时判断宿主是否已退出登录。

| 情况 | 返回 |
| --- | --- |
| 上游会话有效 | `{"code":0,"data":{"valid":true},"msg":"ok"}` |
| 未带本项目 JWT | 401 `未登录或权限不足` |
| 上游凭据缺失 / 过期 / 被拒 | 401，并清除本地保存的上游凭据 |

同一组代理接口还有：

- `GET /api/newapi/tokens` → `{ items: [{ id, name, maskedKey }] }`，列表已脱敏
- `POST /api/newapi/tokens/:id/key` → `{ key: "sk-..." }`，完整密钥只在这次响应出现
