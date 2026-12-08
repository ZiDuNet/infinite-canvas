---
title: 部署与鉴权模式
description: 账号体系、子路径挂载、对象存储与嵌入配置
---

# 部署与鉴权模式

本项目可以三种形态运行，区别只在环境变量和反向代理配置，代码与数据完全一致。

| 形态 | 适用场景 | 用户感知 |
| --- | --- | --- |
| 独立部署 | 自建账号体系，直接从域名打开 | 输账号密码登录 |
| 同域子路径 | 挂在主站域名下（如 `/canvas`） | 主站登录过就直接进 |
| 跨域嵌入 | 挂在第三方页面的 iframe 里 | 父页面自动登录 |

---

## 一、鉴权模式

`AUTH_MODE` 决定账号从哪里来。

```bash
AUTH_MODE=local     # 默认。本项目自己维护账号，可注册
AUTH_MODE=newapi    # 账号由 new-api 承担，注册也在 new-api 完成
AUTH_MODE=embed     # 与 newapi 等价，保留给强调"嵌入"语义的部署
```

非法取值会打印 `WARNING` 并回退到 `local`。

### `newapi` / `embed`

两者共用同一套上游账号，区别只是语义。都支持两条入口：

- **密码登录**：`POST /api/auth/login` 转发到上游，成功后签发本项目 JWT
- **令牌接管**：`POST /api/auth/adopt`，用宿主投递的 access token 换取本项目 JWT

```bash
NEW_API_BASE_URL=https://aiapi2.leefun.top
```

出站请求固定 5 秒超时，上游不可达时返回明确提示而不是挂住。

### 注册

`local` 模式下本项目自己处理注册。其余模式下 `POST /api/auth/register` 返回 403，注册统一到上游完成。

### 角色映射

上游 `role >= 10` 映射为本项目管理员，其余为普通用户。只做升级不做降级：手工授予的本地管理员不会被上游普通账号覆盖。

---

## 二、同域子路径部署（推荐）

把画布挂在主站的 `/canvas` 下，两者同域，浏览器的 cookie 天然共享。

### 构建

`NEXT_PUBLIC_BASE_PATH` 是构建期变量，**build 与 start 必须传同一个值**，否则静态资源路径会错。

```bash
cd web
NEXT_PUBLIC_BASE_PATH=/canvas bun run build
cp -r .next/static .next/standalone/.next/static
cp -r public .next/standalone/public
```

### 启动

```bash
NEXT_PUBLIC_BASE_PATH=/canvas \
AUTH_MODE=newapi \
NEW_API_BASE_URL=https://aiapi2.leefun.top \
PORT=3100 \
API_BASE_URL=http://127.0.0.1:8080 \
node .next/standalone/server.js
```

`API_BASE_URL` 指向本项目的 Go 后端，Next 的 `/canvas/api/*` 会代理过去。

### 反向代理

```nginx
location /canvas/ {
    proxy_pass http://127.0.0.1:3100/canvas/;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_http_version 1.1;
    proxy_buffering off;
    proxy_read_timeout 600s;
}

# 主站自己的接口，注意不要被上面的 location 抢走
location /api/ {
    proxy_pass http://127.0.0.1:3001;
}
```

`/canvas/` 与 `/api/` 是两个独立前缀：画布的接口在 `/canvas/api/*`，不会和主站的 `/api/*` 冲突。

### 自动登录

同域时画布启动会调一次上游的刷新接口：

```
POST /api/user/auth/refresh     credentials: include
```

cookie 由浏览器自动携带，成功则直接用返回的 access token 换取本项目会话。用户在主站登录过就不会看到画布登录页。

这个请求走**绝对路径**（不带 `basePath`），指向主站而不是画布后端。

---

## 三、独立域名部署

```bash
AUTH_MODE=newapi
NEW_API_BASE_URL=https://aiapi2.leefun.top
PORT=8080
```

```nginx
location / {
    proxy_pass http://127.0.0.1:3100;
    proxy_set_header Host $host;
    proxy_buffering off;
    proxy_read_timeout 600s;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}
```

**不要设置** `NEXT_PUBLIC_BASE_PATH`。

此时用户访问画布会看到登录页，用主站账号密码登录。同样有「还没有账号？去主站注册」的指引，地址可用环境变量覆盖：

```bash
NEXT_PUBLIC_SIGNUP_URL=https://你的域名/sign-up
```

### 允许主站以外的来源调用

如果画布需要直接调主站接口（而不是通过本项目后端代理），主站要放行：

```
CORS_ALLOW_ORIGINS=https://canvas.example.com
```

走本项目代理（`/api/newapi/*`）时不需要这一步。

---

## 四、跨域嵌入

画布以 iframe 形式挂在第三方页面里。

### 宿主侧

菜单勾选「共享登录态」，并把画布域名加进白名单。宿主会发这两种消息：

```js
// 子页面就绪后投递会话
{ type: 'newapi:session', version: 1, user: {...}, accessToken: '...' }

// 用户退出时通知
{ type: 'newapi:logout' }
```

### 握手时序

```
画布检测到 window.parent !== window
      ↓
postMessage({ type: 'newapi:ready' })
      ↓
宿主校验来源 → postMessage({ type: 'newapi:session', accessToken })
      ↓
画布调 POST /api/auth/adopt 换会话
```

画布接受这些字段写法，宿主用哪种都行：

```js
{ accessToken }  |  { token }  |  { data: { accessToken } }  |  { data: { token } }
```

### 会话失效

三种情况都会让画布退出：

| 时机 | 触发 |
| --- | --- |
| 宿主主动退出 | 收到 `newapi:logout` 立即清 |
| 页面刷新 | 调 `/api/newapi/validate` 探活，上游失效就清 |
| 调业务接口 | 后端返回 401，清凭据 |

`newapi:logout` 需要在宿主侧配置事件订阅，否则只能靠刷新兜底。

---

## 五、对象存储

图片、视频、音频的上传与生成产物都走同一套存储配置。

| 配置项 | 说明 |
| --- | --- |
| endpoint | 如 `https://oss-cn-hangzhou.aliyuncs.com` |
| region | 如 `cn-hangzhou`，缺省 `auto` |
| bucket | 桶名 |
| accessKeyId / secretAccessKey | 访问凭据 |
| bucketInHost | 阿里云 OSS 勾选 |
| publicBaseUrl | **公网访问前缀，必须填对** |
| pathPrefix | 可选，对象键前缀 |

支持 S3 协议与 WebDAV，配置写在「系统设置 → 对象存储」的数据库里，**不读环境变量**。

### 为什么 `publicBaseUrl` 很关键

视频与生图接口只接受**可公网访问的 URL**，不接受文件上传。内联的参考图会先上传到对象存储再转成 URL 交给上游。如果 `publicBaseUrl` 填错，上传能成功但上游拉不到图。

### 自动同步开关

```
系统设置 → 对象存储 → 全部素材云端同步
```

关闭时素材只存在浏览器 IndexedDB（换设备就没了）。开启后上传与生成产物会自动转存到对象存储。

**顺序**：先配好存储并点「测量」确认连通，再打开这个开关。只开开关不配存储，同步会静默跳过。

### 已知限制

局域网 MinIO 这类私网 endpoint 会被 SSRF 防护拦截，`AllowPrivateNetwork` 目前只在 WebDAV 通道生效。公网 OSS / R2 / AWS 不受影响。

---

## 六、环境变量速查

| 变量 | 默认 | 说明 |
| --- | --- | --- |
| `AUTH_MODE` | `local` | `local` / `newapi` / `embed` |
| `NEW_API_BASE_URL` | `https://aiapi2.leefun.top` | 上游地址 |
| `PORT` | `8080` | 后端端口 |
| `DATABASE_DSN` | `data/infinite-canvas.db` | SQLite 路径 |
| `JWT_SECRET` | `infinite-canvas` | **生产必须修改** |
| `JWT_EXPIRE_HOURS` | `168` | 本地会话有效期 |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | `admin` / `infinite-canvas` | `local` 模式的初始管理员 |
| `API_BASE_URL` | `http://127.0.0.1:8080` | Next 代理目标 |
| `NEXT_PUBLIC_BASE_PATH` | 空 | 子路径部署时填 `/canvas` |
| `NEXT_PUBLIC_SIGNUP_URL` | 上游 `/sign-up` | 登录页注册指引地址 |

---

## 七、上线检查清单

- [ ] `JWT_SECRET` 改成随机值
- [ ] `AUTH_MODE` 与运营方式一致
- [ ] 对象存储配好且「测量」通过
- [ ] 打开「全部素材云端同步」
- [ ] 主站后台配好轮播图（不配则不显示）
- [ ] 主站后台配好顶部公告（不配则不显示）
- [ ] 子路径部署时确认 `NEXT_PUBLIC_BASE_PATH` 在 build 与 start 中一致
- [ ] 跨域嵌入时确认宿主已订阅 `logout` 事件
