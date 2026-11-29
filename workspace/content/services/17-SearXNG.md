# SearXNG（`searxng`）

SearXNG 本地聚合元搜索引擎与 JSON Search API，适合 AI Agent 联网检索与本地搜索实验。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `searxng` |
| 模板目录 | `services/searxng-start-local/` |
| 镜像与版本 | `searxng/searxng:2026.9.25-487f51922` |
| 容器名称 | `searxng` |
| 宿主机地址 | `http://127.0.0.1:8888` |
| 容器内地址 | `http://searxng:8080` |
| 探针方式 | HTTP `GET http://127.0.0.1:8888` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up searxng
```

首次启动会自动生成随机 32 位 Hex `SEARXNG_SECRET` 并写入 `~/.code-ark/services/searxng-start-local/.env`。

### 原生 Compose 启动

```bash
cd services/searxng-start-local
cp .env.example .env
# 在 .env 中填写 SEARXNG_SECRET（例如 openssl rand -hex 16）
docker compose up -d
```

## 环境变量与配置

| 变量名 | `.env.example` 默认值 | 工具箱自动生成规则 | 说明 |
| --- | --- | --- | --- |
| `SEARXNG_SECRET` | 空 | 随机 32 位 Hex | 会话签名密钥（必填） |
| `SEARXNG_PORT` | `8888` | 保持 `8888` | 宿主机监听端口 |

- 引擎与输出格式配置位于 `settings.yml`（只读挂载到容器）。
