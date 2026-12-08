---
title: Fork 变更说明与上游合并指南
description: 相对上游做过哪些改动、上游更新时怎么合并
---

# Fork 变更说明与上游合并指南

本仓库是 [tigerowo/infinite-canvas](https://github.com/tigerowo/infinite-canvas) 的 fork，
改造成可对接 LeeFun 中转站（new-api）的版本。

基线提交：`289fd70 feat: add UCloud support`

相对基线共 **65 个文件**（新增 21、修改 44，+2945 / -158）。

---

## 一、仓库关系

```
origin    https://github.com/ZiDuNet/infinite-canvas      你的 fork
upstream  https://github.com/tigerowo/infinite-canvas     原作者
```

日常：

```bash
git fetch upstream
git log --oneline HEAD..upstream/main          # 上游新增了什么
git rebase upstream/main                       # 变基到最新
git push origin main
```

---

## 二、改动总览

| 模块 | 目标 | 影响面 |
| --- | --- | --- |
| 鉴权 | 账号交给 new-api，支持嵌入自动登录 | 后端 auth + 前端登录页/启动逻辑 |
| 渠道 | 精简为 6 个，LeeFun 置顶默认 | 渠道列表、配置面板、后台设置 |
| API Key | 从上游密钥列表下拉选择 | 新增选择组件 + 代理接口 |
| 视频 | 兼容 LeeFun 的 JSON 接口 | 请求体转换、参考图上传 |
| 站点 | 轮播图与公告后台可配 | 新增两张表 / settings 字段 + 后台页 |
| 部署 | Docker + .env 说明 | compose、env、文档 |

---

## 三、新增文件（上游不会动，合并安全）

这些文件上游不存在，rebase 时不会冲突。

### 后端

```
handler/banner.go                     轮播图 CRUD
handler/newapi_proxy.go               上游密钥代理 + 会话探活
handler/leefun_video_media.go         内联 data URL → 对象存储 URL
handler/leefun_video_multipart.go     multipart 表单 → JSON
handler/leefun_video_multipart_test.go 上述转换的单元测试
model/banner.go                       Banner 表
model/user_upstream_token.go          上游凭据表
repository/banner.go
repository/user_upstream_token.go
service/banner.go
service/newapi_auth.go                上游登录 / 令牌接管 / 角色映射
service/newapi_proxy.go               上游调用封装与 401 清理
```

### 前端

```
web/src/lib/newapi-tokens.ts                     密钥列表与探活
web/src/components/api-key-select.tsx            密钥下拉选择
web/src/services/api/banners.ts                  轮播图接口
web/src/app/(admin)/admin/banners/page.tsx       轮播图管理页
web/src/app/(admin)/admin/banners/use-admin-banners.ts
web/src/app/(admin)/admin/banners/components/banner-image-upload.tsx
web/src/app/(admin)/admin/announcements/page.tsx 顶部公告管理页
```

---

## 四、修改文件（合并需关注）

### 4.1 高风险：上游很可能也在改

这些文件上游改动频繁，rebase 时最容易冲突。冲突时**优先保留上游新功能，再把我们的改动重新叠上去**。

| 文件 | 我们改了什么 | 冲突时的处理 |
| --- | --- | --- |
| `web/src/lib/model-channel.ts` | 渠道数组精简为 6 项，新增 `leefun` / `leefun-video` 置顶 | 上游新增的渠道**保留**，放在我们的 6 项之后；`defaultModelChannelProtocol` 保持 `leefun` |
| `web/src/stores/use-config-store.ts` | 默认渠道改 leefun，`defaultConfig.baseUrl` 改上游地址 | 保留上游新增的字段，只改默认值 |
| `web/src/lib/video-model-capabilities.ts` | `supportsVideoFrameReferences` 对 `leefun-video` 直接返回 true | 这段判断放在函数最前面，让上游的新白名单照常生效 |
| `web/src/app/(user)/page.tsx` | 删除硬编码 `HOME_BANNERS`，轮播改由组件自己拉接口 | 上游若又加回硬编码轮播，**删掉**即可 |
| `web/src/app/(user)/home-banner-carousel.tsx` | 删除 `FALLBACK_BANNERS`，空数据不渲染 | 保留我们的删除 |
| `web/src/app/(user)/login/page.tsx` | 副标题按模式变化 + 注册指引链接 | 上游若改文案，把我们的条件表达式套上去 |
| `web/src/components/layout/client-root-init.tsx` | 加 iframe 握手、退出同步、启动探活 | 三个 effect 相互独立，冲突时整段保留 |
| `web/src/services/api/request.ts` | 无功能改动（曾加过 basePath，已回滚） | 直接取上游版本即可 |
| `service/settings.go` | `allowRegister` 非 local 强制 false、`Public.Storage` 填充、`Auth.Mode` | 保留我们的三处赋值 |
| `router/router.go` | 新增 `/api/auth/adopt`、`/api/newapi/*`、`/api/banners`、`/api/admin/banners` | 上游新增路由照常加，我们的四条保留 |
| `handler/ai.go` | 图片/文本入口接入内联媒体转换 | 挂在 `serveParameterTranslation` 之后 |
| `handler/video_task.go` | 视频入口接入 multipart 转换与内联媒体转换 | 挂在 `resolveAIProxyPath` 之前 |

### 4.2 中风险：上游偶尔会改

| 文件 | 我们改了什么 |
| --- | --- |
| `handler/auth.go` | `Register` 非 local 返回 403；`Login` 按模式分流；新增 `Adopt` |
| `handler/response.go` | `FailError` 支持自定义状态码（401） |
| `model/user.go` | 用户表加 `ExternalID` |
| `model/setting.go` | `PublicSetting` 加 `Announcements`，`Auth` 加 `Mode` |
| `repository/db.go` | AutoMigrate 注册 `Banner` 与 `UserUpstreamToken` |
| `repository/user.go` | 按 `external_id` 查用户、删用户时级联删凭据 |
| `service/auth.go` | 注册拦截、`SaveUser` 保留 `ExternalID` |
| `config/config.go` | `AUTH_MODE`、`NEW_API_BASE_URL` 及归一化 |
| `web/src/app/(admin)/admin/layout.tsx` | 侧边栏加「轮播图」「顶部公告」两项 |
| `web/src/app/(admin)/admin/settings/page.tsx` | 默认渠道改 leefun，API Key 换选择组件 |
| `web/src/components/layout/app-config-modal.tsx` | 同上 |
| `web/src/components/layout/announcement-banner.tsx` | 公告改从 settings 读，删除硬编码 |
| `web/src/constant/navigation-tools.ts` | 删除 `music`（无对应路由） |
| `web/src/app/layout.tsx` | 站点标题改「工作台」 |
| `web/src/components/layout/app-top-nav.tsx` | 品牌名改「工作台」 |

### 4.3 低风险：文档与部署

```
.env.example
docker-compose.yml
README.md
docs/index.md
docs/backend/{api-response,backend-database,system-settings}.md
docs/progress/{pending-test,todo}.md
docs/overview/deployment.md
web/next.config.ts          （只改过 basePath，已回滚，与上游一致）
```

---

## 五、合并流程

```bash
git fetch upstream
git log --oneline HEAD..upstream/main            # 看上游改了什么

git status                                        # 确保工作区干净
git rebase upstream/main

# 冲突时：
#   1. 先看上游这次改了什么（git log -p upstream/main -- <文件>）
#   2. 保留上游的新能力
#   3. 把我们的改动重新叠上去
#   4. git add <文件> && GIT_EDITOR=true git rebase --continue

cd web && ./node_modules/.bin/tsc --noEmit -p tsconfig.json
go build ./...
bun run build

git push origin main
```

### 常见冲突的解决思路

**上游新增了渠道**

`model-channel.ts` 里把上游新条目**追加**到我们 6 项之后，`defaultModelChannelProtocol` 保持 `leefun`。后端 `handler/` 里对应协议的实现原样保留即可，不需要删。

**上游改了渠道数组结构**

我们的 `leefun` 条目只需要 `value` / `label` / `baseUrl` 三个字段，按上游新结构补齐就行。

**上游重构了视频请求体**

`handler/leefun_video_multipart.go` 只依赖 `multipart.Reader` 解析，与上游的归一化逻辑解耦。冲突时把我们的转换挂到上游新入口的**最前面**（拿到原始 body 时）。

**上游改了 `PublicSetting`**

`Announcements` 字段与 `Auth.Mode` 都是新增字段，按上游结构补进去即可。

**上游改了登录页**

我们只改了两处：副标题的条件表达式、注册指引。把这两段贴进上游新版即可。

---

## 六、回滚

只想保留上游、不要我们的改动：

```bash
git reset --hard upstream/main
git push --force origin main
```

只想关掉某个功能而不回滚代码：

| 功能 | 关闭方式 |
| --- | --- |
| LeeFun 渠道 | 后台把渠道 baseUrl 改回官方地址 |
| 自动登录 | `AUTH_MODE=local` |
| 上游密钥下游 | 不用即可，接口存在但不影响 |
| 轮播图 / 公告 | 后台清空列表，前端不渲染 |
| 素材云端同步 | 关掉「全部素材云端同步」 |

---

## 七、本地验证清单

改完代码后必跑：

```bash
go build ./...
go test ./handler/ ./service/
cd web && ./node_modules/.bin/tsc --noEmit -p tsconfig.json
cd web && bun run build
```

功能验证：

```bash
# 鉴权模式
curl -s http://127.0.0.1:8080/api/settings | jq '.data.auth'

# 密码登录
curl -s -X POST http://127.0.0.1:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"<上游账号>","password":"<密码>"}' | jq '.code,.data.user'

# 令牌接管（嵌入）
curl -s -X POST http://127.0.0.1:8080/api/auth/adopt \
  -H 'Content-Type: application/json' \
  -d '{"accessToken":"<上游 access_token>"}' | jq '.code'

# 上游会话探活
curl -s http://127.0.0.1:8080/api/newapi/validate \
  -H "Authorization: Bearer <本项目 token>" | jq '.data'

# 轮播图
curl -s http://127.0.0.1:8080/api/banners | jq '.data'
```
