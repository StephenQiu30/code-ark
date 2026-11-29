# Sentinel（`sentinel`）

Alibaba Sentinel 流量控制、熔断降级与系统自适应保护控制台。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `sentinel` |
| 模板目录 | `services/sentinel-start-local/` |
| 镜像与版本 | `bladex/sentinel-dashboard:1.8.10` |
| 容器名称 | `sentinel-standalone` |
| 宿主机端口 | Dashboard `http://127.0.0.1:8858` · API `8719` |
| 容器内地址 | `http://sentinel:8858` |
| 默认登录账号 | `sentinel` / `sentinel` |
| 探针方式 | HTTP `GET http://127.0.0.1:8858` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up sentinel
```

### 原生 Compose 启动

```bash
cd services/sentinel-start-local
cp .env.example .env
docker compose up -d
```

## 环境变量

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `SENTINEL_DASHBOARD_PORT` | `8858` | 控制台监听端口 |
| `SENTINEL_API_PORT` | `8719` | 客户端通信端口 |
| `TZ` | `Asia/Shanghai` | 容器时区 |
