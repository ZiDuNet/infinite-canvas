---
title: TODO
description: 当前项目后续值得处理的事项
---

# TODO

本文档用来记录当前项目后续比较值得处理的事项。

## 待处理

- **内网对象存储被 SSRF 防护拦截**：`service/storage.go` 的 S3 通道会拒绝私网 endpoint，`AllowPrivateNetwork` 目前只在 WebDAV 生效。局域网 MinIO 这类场景需要放开；公网 OSS / R2 / AWS 不受影响。
- **视频参考图前置上传**：当前由 `handler/leefun_video_media.go` 在转发前兜底把 data URL 上传后替换为 URL。建议前端在 `createVideoRequestBody` 阶段就先上传拿 URL，减少后端解码与内存占用。
- **嵌入模式端到端验证**：`AUTH_MODE=embed` 的后端 `/api/auth/adopt` 已实测，前端 `client-root-init.tsx` 的 iframe 检测与 `postMessage` 握手尚未在真实父窗口里跑通。
- **基线测试失败**：`direct-registry.test.ts`（期望 key 集合仍含 tokendance）与 `kling-models.test.ts`（channel identity 用例）在本次改动前即失败，需按新渠道集合更新断言。
