# Nacos（`nacos`）

Alibaba Nacos v3 服务注册与配置中心（单机模式），使用固定名称命名卷 `nacos-start-local-data` 持久化配置数据。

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

### 一键启动（推荐）

```bash
./bin/codeark up nacos
```

首次启动会自动生成符合 Nacos 要求的 32 字节 Base64 `NACOS_AUTH_TOKEN` 与随机 `NACOS_AUTH_IDENTITY_VALUE`。

### 原生 Compose 启动

```bash
cd services/nacos-start-local
cp .env.example .env
docker compose up -d
```

## 环境变量与默认密钥

| 变量名 | `.env.example` 默认值 | 工具箱自动生成规则 | 说明 |
| --- | --- | --- | --- |
| `NACOS_AUTH_TOKEN` | Base64 示例值 | 随机 32 字节 Base64 | 必须为 Base64 编码且解码后 ≥ 32 字节 |
| `NACOS_AUTH_IDENTITY_KEY` | `serverIdentity` | 保持 `serverIdentity` | 服务端节点标识 Key |
| `NACOS_AUTH_IDENTITY_VALUE` | `nacos-server-stephenqhd30` | 随机 32 位 Hex | 服务端节点标识 Value |
| `NACOS_TIME_ZONE` | `Asia/Shanghai` | 保持 `Asia/Shanghai` | 容器时区 |

> 持久化说明：Compose 自动创建固定名称卷 `nacos-start-local-data`，`stop` 与 `down` 均保留数据；仅 `down -v` 会请求删除该卷。
