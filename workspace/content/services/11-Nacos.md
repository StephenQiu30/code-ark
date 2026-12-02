# Nacos（`nacos`）

Alibaba Nacos v3 服务注册与配置中心（单机模式），使用固定名称命名卷 `nacos-start-local-data` 持久化配置数据。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/nacos-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `nacos` |
| 模板目录 | `services/nacos-start-local/` |
| 镜像与版本 | `nacos/nacos-server:v3.3.0` |
| 容器名称 | `nacos-standalone` |
| 宿主机端口 | Console `http://127.0.0.1:8840` · Server HTTP `http://127.0.0.1:8848/nacos` · gRPC `9848–9850` |
| 容器内地址 | `http://nacos:8848/nacos` |
| 探针方式 | HTTP `GET http://127.0.0.1:8848/nacos/v1/console/health/readiness` |

## 启动方式

```bash
cd services/nacos-start-local
test -f .env || cp .env.example .env
# 按下方配置说明填写 .env
docker compose up -d
```

## 环境变量与配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `NACOS_AUTH_TOKEN` | Base64 示例值 | 必须为 Base64 编码且解码后 ≥ 32 字节 |
| `NACOS_AUTH_IDENTITY_KEY` | `serverIdentity` | 服务端节点标识 Key |
| `NACOS_AUTH_IDENTITY_VALUE` | `nacos-server-stephenqhd30` | 服务端节点标识 Value |
| `NACOS_TIME_ZONE` | `Asia/Shanghai` | 容器时区 |

> 持久化说明：Compose 自动创建固定名称卷 `nacos-start-local-data`，`stop` 与 `down` 均保留数据；仅 `down -v` 会请求删除该卷。
