# RSSHub（`rsshub`）

RSSHub 信息聚合与 RSS 路由生成服务，采用内置 Chromium 的 bundled 镜像，支持动态渲染路由。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/rsshub-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `rsshub` |
| 模板目录 | `services/rsshub-start-local/` |
| 镜像与版本 | `diygod/rsshub:chromium-bundled-2026-09-24` |
| Compose 服务名 | `rsshub` |
| 宿主机地址 | `http://127.0.0.1:1200` |
| 容器内地址 | `http://rsshub:1200` |
| 探针方式 | HTTP `GET http://127.0.0.1:1200` |

## 启动方式

```bash
cd services/rsshub-start-local
test -f .env || cp .env.example .env
docker compose up -d
```

## 环境变量

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `RSSHUB_PORT` | `1200` | 宿主机监听端口 |
