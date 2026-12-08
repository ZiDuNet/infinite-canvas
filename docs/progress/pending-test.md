---
title: 待测试
description: 当前版本已实现但仍需人工验证的变更项
---

# 待测试

## new-api 鉴权模式

- 新增环境变量 `AUTH_MODE`（`local` 默认 / `newapi` / `embed`）和 `NEW_API_BASE_URL`（默认 `https://aiapi2.leefun.top`），出站请求固定 5 秒超时。
- `AUTH_MODE=newapi`：`POST /api/auth/login` 改为向 new-api `POST /api/user/login` 转发用户名密码（404 时回退 `/api/user/auth/login`），再用 `Authorization: Bearer` 调 `/api/user/self` 取用户信息，按 `external_id` upsert 本地映射用户后签发本项目 JWT。
- `AUTH_MODE=embed`：新增 `POST /api/auth/adopt`（请求体 `{ accessToken }`）。前端在 iframe 中启动时向父窗口发送 `{ type: "newapi:ready" }`，收到 `{ type: "newapi:session", accessToken }` 后自动换取本项目 session。
- 非 `local` 模式下 `POST /api/auth/register` 返回 HTTP 403 与 `registration is managed by the upstream service`，登录页隐藏注册入口。
- 待人工验证：上游登录成功与失败提示、映射用户角色（上游 `role >= 10` 映射为本地 admin）、iframe 父窗口下发 token 的完整链路、上游不可达时的 5 秒超时提示。

## new-api 密钥代理

- `newapi` 登录与 `embed` adopt 成功后，把上游 `access_token` 存入新表 `user_upstream_tokens`（`user_id` 主键），`local` 模式不写入。
- 新增 `GET /api/newapi/tokens`（返回 `data.items[{ id, name, maskedKey }]`）与 `POST /api/newapi/tokens/:id/key`（返回 `data.key`），都要求本项目登录态，上游凭据由服务端取用，前端不传。
- 上游登录态缺失/过期/被上游拒绝时返回 HTTP 401 并清除本地凭据，前端提示重新登录；上游不可达或超时返回明确 message，本地凭据保留。
- 待人工验证：真实 new-api 账号下的密钥列表与完整 key 读取、key 过期后下拉重新登录提示、上游 5 秒超时提示。

## 首页轮播图后台配置

- 新增 `banners` 表与 `model.Banner`，启动时随 `AutoMigrate` 自动创建。
- 接口：`GET /api/banners`（公开，仅启用项按 `sort` 升序）、`GET /api/admin/banners`（管理员，全部）、`PUT /api/admin/banners`（管理员，`{ items: [...] }` 整批替换并按传入顺序重排 `sort`）。
- 首页 `home-banner-carousel.tsx` 改为挂载时拉取 `/api/banners`，只渲染启用项；接口失败或没有启用项时回退到内置兜底图，不白屏。
- 管理后台新增 `管理后台 → 轮播图`（`/admin/banners`）：表格列出轮播项，可新增、编辑、删除、上移下移、切换启用，改动先在本地草稿里，点「保存」后统一调 `PUT /api/admin/banners`。
- 待人工验证：后台增删改排序后首页展示顺序、禁用项不展示、接口不可用时的兜底图、保存后刷新仍保留。

## 对象存储 S3 兼容确认

- 确认现有实现已完整支持 S3 兼容对象存储（阿里云 OSS / R2 / MinIO / AWS S3）：`model.StorageProvider` 与 `StorageObjectProviderInput` 均包含 `endpoint`、`region`、`bucket`、`bucketInHost`、`accessKeyId`、`secretAccessKey`，`service/storage.go` 自带 SigV4 签名，完成上传、读取（含 Range）、删除与 `ListObjectsV2` 容量统计。
- 用户上传与生成结果转存共用同一条链路：`POST /api/v1/files` → `service.UploadStorageObjectWithProvider` → `putS3Object` / `putWebDAVObject`；`service/user_data.go` 只保存配置 JSON，不写文件，没有绕过 provider 的路径。
- `.env.example` 已补充对象存储必填字段与阿里云 OSS 取值示例，并注明实际配置在管理后台「系统设置 → 对象存储」保存到数据库，不读取环境变量。
- 待人工验证：填入 OSS 后上传一张图，确认对象落在桶内 `pathPrefix` 目录并可读取。

## 渠道列表精简与 LeeFun 默认渠道

- `web/src/lib/model-channel.ts` 的下拉列表精简为 `leefun`、`leefun-video`、`openai`、`gemini`、`ark`、`comfyui` 六项，LeeFun 两项置顶；`grok2api`、`minimax`、`apimart`、`88api`、`tokendance`、`runninghub`、`autodl`、`kie`、`mimo` 从下拉下线，仅保留在内部类型与默认地址表中，供历史渠道数据和既有服务层继续引用，后端 handler 未改动。
- LeeFun 两项的 `baseUrl` 均为 `https://aiapi2.leefun.top`（不带 `/v1`）：前端 `buildApiUrl` 与后端 `buildOpenAIModelChannelURL` 都会自动补 `/v1`，视频走标准 `POST /v1/videos`、`GET /v1/videos/{id}`、`GET /v1/videos/{id}/content`。
- 新建渠道（用户设置弹窗、管理后台渠道抽屉）以及全新本地默认渠道的初始协议改为 `leefun`，默认渠道名为「LeeFun 中转」。
- 新增 `web/src/lib/newapi-tokens.ts`：`fetchNewApiTokens()` 走本地代理 `GET /api/newapi/tokens`，`fetchFullTokenKey(id)` 走 `POST /api/newapi/tokens/{id}/key`；两者都只带本项目登录 token（复用 `services/api/request`），列表请求有进程内缓存，前端不再直连 new-api。
- API Key 输入改为 `web/src/components/api-key-select.tsx`：默认下拉列出已有密钥（`名称 · 脱敏 key`），选中后自动填入完整 key，最后一项「手动输入」切回原密码输入框；密钥列表读取失败或为空时直接回退到手动输入。
- 待人工验证：下拉只剩六项且 LeeFun 在首位、新建渠道默认 LeeFun、选择已有密钥能填入完整 key 并成功调用、后端 `/api/newapi/tokens` 与 `/api/newapi/tokens/{id}/key` 可用（不可用时控件自动回退手动输入）。

## LeeFun 视频渠道的参考图上传兜底

背景：LeeFun 视频接口只接受可公网访问的 URL，既不支持 multipart 文件上传，也不接受 data URL。

实现：`handler/leefun_video_media.go` 在转发前递归扫描请求体，把所有 `data:` 开头的字符串解码并上传到已配置的对象存储，替换成公网 URL；超过 25MB 直接报错提示先上传再引用。仅在 `protocol = leefun-video` 时生效，其余渠道行为不变；未配置对象存储时保持原样放行，由上游返回明确错误。

待测：
- 视频参考图以 data URL 传入时，能被上传并替换成 URL，任务正常创建
- 未配置对象存储时，错误信息明确指出上传失败而不是静默失败
- 超过 25MB 的参考图返回"请先上传后再引用 URL"
- 非 leefun-video 渠道的视频请求不受影响

## 嵌入模式（AUTH_MODE=embed）端到端

验证方式：临时父页面内嵌 `/canvas`，模拟 pay-hub 投递 `newapi:session`。

结果：子页面检测到 iframe 后发出 `newapi:ready`，父窗口收到并投递会话，前端随即调用 `POST /api/auth/adopt`（后端 200，用时 1.19s，内含向 new-api 校验的往返）。使用伪造 token 时校验必然失败，因此画布停留在未登录态——符合预期；换成真实 access token 即可自动登录。

待人工确认：在真实 pay-hub 菜单里以 `iframe` + `shareSession` 打开画布，走通一次真实登录。

## LeeFun 视频的 multipart 表单转换

背景：画布默认视频分支发出 `multipart/form-data`（`input_reference[]` / `first_frame_url` 等字段，文件直接上传），而 LeeFun 的 `/v1/videos` 只解析 JSON，参考图必须是可公网访问的 URL。

实现：`handler/leefun_video_multipart.go` 在选中 `leefun-video` 渠道后、转发前把表单拆开——文件上传到对象存储换成 URL，字段名映射成 `VideoRequest`：

| 表单字段 | JSON 字段 |
| --- | --- |
| `input_reference[]` | `images[]` |
| `video_reference[]` | `videos[]` |
| `audio_reference[]` | `audios[]` |
| `first_frame_url` | `first_frame` |
| `last_frame_url` | `last_frame` |

`seconds` / `duration` / `seed` 从字符串转数字，`generate_audio` / `archive` 转布尔；缺 `model` 直接报错。非表单请求原样放行。

单元测试 `handler/leefun_video_multipart_test.go` 覆盖：字段映射、URL 数组合并、非表单透传、缺 model 报错，4 项全通过。

**前置条件**：文件必须能上传，所以必须先在「系统设置 → 对象存储」配置 S3 兼容存储。未配置时（`local_indexeddb` 模式）上传会失败，整个视频请求随之失败——但只传 URL、不带文件的请求不受影响。

## 鉴权模式：newapi 同时支持密码登录与嵌入接管

调整：`AdoptNewAPISession` 原本只在 `AUTH_MODE=embed` 时可用，导致「独立访问 + 嵌入」必须部署两套。现在改为 `UsesUpstreamAuth()` 判定——`newapi` 与 `embed` 共用同一套 new-api 账号体系，两个模式都允许 `POST /api/auth/adopt`；`local` 模式没有上游可比对，继续拒绝。

前端同步：
- `client-root-init.tsx` 的 iframe 握手不再无条件触发，`AUTH_MODE=local` 时直接跳过，避免每次加载都白试一次被后端拒绝。
- 登录页副标题改为「账号密码由 new-api 服务校验；嵌在宿主页面里时会自动登录。」

待测：
- `AUTH_MODE=newapi` 下，直接访问可用账号密码登录；嵌在 iframe 里自动登录，两条入口都通。
- `AUTH_MODE=local` 下，iframe 里不再发起 `newapi:ready`。
- `AUTH_MODE=embed` 行为与之前一致（等价 newapi）。

## 图片入口的内联媒体兜底与视频首尾帧

补充两处此前遗漏的覆盖：

- `handler/ai.go` 的 `proxyAIRequest`（`/images/generations`、`/images/edits`、`/chat/completions` 都走它）现在也对 `leefun` / `leefun-video` 渠道执行内联媒体转换。LeeFun 的 `ImageRequest.images` 同样是 URL 数组，图片工作台若传 data URL 会被上游拒绝。
- `web/src/lib/video-model-capabilities.ts` 的 `supportsVideoFrameReferences` 对 `leefun-video` 直接返回 true。`cmb-*` 这类模型名未必命中白名单（例如 `cmb-minimax-h3` 不等于 `minimax-h3`），否则视频工作台会把首尾帧入口藏掉。

核对结论（未改动）：
- 视频工作台 `/video`、图片工作台 `/image` 都只从全局 `useConfigStore` 取渠道与 API Key，改 `app-config-modal` 后自动生效，无需单独改页面。
- 工作流渠道的创建走 `admin/settings` 的 `modelChannelProtocolOptions`，已随着渠道精简只剩 6 项，无法再新建 RunningHub；已有 RunningHub 配置仍可编辑（后端 handler 保留）。
- `minimax-tts.ts`、`grok-tts.ts`、`video-model-capabilities.ts` 里针对已下线渠道的判断保留，仅在旧配置命中时触发，不影响新渠道。

## 登录页与错误提示去掉内部技术名词

面向终端用户的文案不再出现 `new-api`：

- 登录页副标题改为「支持账号密码登录；从平台内嵌打开时会自动登录。」
- 鉴权相关错误提示改为中性表述，例如「登录状态已失效，请重新登录」「无法连接鉴权服务」「登录服务返回异常」。

内部标识（函数名、表名、配置项 `NEW_API_BASE_URL`、代码注释）保持不变，便于排查。

## 提示词来源、行业分类与封面上传

数据与接口
- `prompts` 新增 `source`（`sync` / `manual`）与 `adopted_from`；启动时把历史数据回填为 `sync`
- 新增 `prompt_industries` 与 `prompt_industry_links`，行业分类支持多选
- `GET /api/prompt-industries` 公开读取；`POST` / `DELETE /api/admin/prompt-industries*` 管理
- `POST /api/admin/prompts/:id/adopt` 把同步项复制成手动内容，封面转存到对象存储
- `GET /api/prompts` 与 `GET /api/admin/prompts` 支持 `source`、`industry` 过滤

行为
- 列表排序：`manual` 永远排在 `sync` 前面，同来源内按更新时间倒序
- 同步覆盖时只清理 `source = 'sync'` 的记录，手动内容不会被冲掉
- 后台新建提示词标记为 `manual`；编辑时沿用原来源，避免被全字段覆盖清空
- 删除单条或批量删除时，若封面指向自己的对象存储，会一并清理对象；清理失败只记日志
- 转存的副本会带走标题、提示词、标签与行业分类，与同步流程互不干扰
- 后台封面字段：配置对象存储后出现上传按钮，未配置时只能填链接
- 用户端 `/prompts` 的筛选从「同步分组」改为「行业分类」，同步分组仅管理员可见

性能
- 提示词卡片、首页封面、详情弹窗封面都加了 `loading="lazy"`、`decoding="async"` 与长宽比占位

待人工验证
- 部署后现有 624 条是否全部标记为 `sync`
- 后台「行业分类」弹窗能否新增、删除
- 给提示词标注多个行业后，用户端筛选是否生效
- 转存一条同步项，封面是否落到自己的 OSS 域名下，原同步项是否保持不变
- 删除一条手动提示词，OSS 上的封面是否一并消失
- 未配置对象存储时，后台封面字段是否只剩输入框

## 非 LeeFun 渠道的首尾帧字段

- 画布前端固定发 `first_frame_url` / `last_frame_url`，这是 LeeFun 的约定
- OpenAI 兼容渠道只认 `input_reference`，透传会得到 `unexpected file field: first_frame_url`
- 新增归一化：非 LeeFun 渠道下把首帧转成 `input_reference`（已有参考图时保留原值），尾帧丢弃
- multipart 与 JSON 两种请求体都覆盖

待人工验证
- 走 new-api 之类的 OpenAI 兼容渠道发首帧，是否不再报 `unexpected file field`
- `leefun-video` 渠道是否仍按 `first_frame` / `last_frame` 正常透传（不应被这段影响）

## 上游登录态静默续期

背景：new-api 的 access token 只有 15 分钟（`AccessTokenTTL = 15 * time.Minute`），
刷新令牌只写在 `Set-Cookie` 里（`new_api_refresh`，`json:"-"` 不进响应体），
浏览器跨域无法携带。之前画布每 15 分钟就被上游 401 踢回登录页。

做法
- 登录时从上游响应的 `Set-Cookie` 里取出 `new_api_refresh`，存进 `user_upstream_tokens.refresh_token`
- `POST /api/newapi/*` 遇到 401/403 时，先用刷新令牌调 `/api/user/auth/refresh` 续期，再重试一次
- 刷新也失败才清本地凭据并提示重新登录
- 刷新响应如果轮换了刷新令牌，一并更新
- 全程在服务端完成，前端无感知，也不需要改 new-api

另一处改动
- 上游探活失败不再清理画布会话：画布 JWT 有效期 7 天，本地画布、素材库、
  提示词这些不依赖上游的功能不应因为 15 分钟令牌过期而不可用

待人工验证
- 登录后 `user_upstream_tokens.refresh_token` 是否有值
- 放置 15 分钟以上，画布是否仍然可以正常调用 AI 接口而无需重新登录
- 手动把库里的 `access_token` 改成无效值，调 `/api/newapi/validate` 是否返回 `valid: true` 并写回新令牌
- 上游彻底吊销会话后，是否退回到「请重新登录」提示

## 提示词库展示范围

- 新增 `private.prompts.displayMode`，同时在 `public.prompts.displayMode` 下发
- 后台工具栏「显示设置」切换：全部显示 / 只手动 / 只同步 / 都不显示
- 用户端 `GET /api/prompts` 按范围过滤来源，**带关键词搜索时不过滤**（搜索可查全部）
- 「都不显示」时顶部导航隐藏「提示词库」入口，首页提示词区块整段不渲染
- 管理员列表走 `ListPrompts`，不受展示范围影响

## 同步项的删除语义

- 同步导入的记录删除按钮置灰，tooltip 说明「会在下次同步时重建」
- 手动创建与转存副本可以正常删除，并清理 OSS 上的封面

待人工验证
- 后台切换四种显示范围，`/prompts` 是否按预期只显示对应来源
- 「都不显示」时导航与首页区块是否消失
- 在用户端搜索关键词，是否能搜到被范围过滤掉的内容
- 同步项的删除按钮是否置灰、手动项是否仍可删除
