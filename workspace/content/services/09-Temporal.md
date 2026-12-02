# Temporal + UI（`temporal`）

Temporal 持久化工作流引擎与 Web UI，复用 `pgsql` 服务作为持久化存储。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/temporal-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `temporal` |
| 模板目录 | `services/temporal-start-local/` |
| 镜像与版本 | `temporalio/server:1.32.2` · `temporalio/admin-tools:1.32.2` · `temporalio/ui:2.58.1` |
| Compose 服务名 | `temporal-schema-setup`、`temporal`、`temporal-namespace-setup`、`temporal-ui` |
| 前置依赖 | 先启动 `postgres`，使用共享网络 `pgsql-start-local_default` 上的 `pgsql-start-dev` 别名 |
| 宿主机端口 | gRPC `127.0.0.1:7233` · Web UI `http://127.0.0.1:18080` |
| 容器内地址 | `temporal:7233`（兼容 `temporal-start-dev:7233`） |
| 探针方式 | HTTP `GET http://127.0.0.1:18080` |

## 启动方式

先按 [PostgreSQL 指南](01-PostgreSQL.md) 配置并启动 PostgreSQL，确认数据库可连接。随后从仓库根目录进入 Temporal 服务目录。

```bash
cd services/temporal-start-local
test -f .env || cp .env.example .env
# 将 PGSQL_USER、PGSQL_PASSWORD 填为现有 PostgreSQL 凭据
docker compose up -d
```

## 环境变量与默认配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `TEMPORAL_VERSION` / `TEMPORAL_UI_VERSION` | `1.32.2` / `2.58.1` | Server 与 Schema 初始化工具版本 |
| `PGSQL_DOCKER_NETWORK` | `pgsql-start-local_default` | 外部 PostgreSQL 网络名 |
| `TEMPORAL_POSTGRES_HOST` | `pgsql-start-dev` | PostgreSQL 在共享网络上的 DNS 名称 |
| `PGSQL_USER` / `PGSQL_PASSWORD` | `user` / `your_existing_pgsql_password_here` | 复用 PostgreSQL 账号密码（必填） |
| `TEMPORAL_NAMESPACE` | `default` | 默认创建的 Namespace（保留期 3 天） |

## 初始化与持久化

- 启动顺序：`temporal-schema-setup`（创建 `temporal` 与 `temporal_visibility` 双库并迁移 Schema）→ `temporal` → `temporal-namespace-setup` → `temporal-ui`。
- 数据持久化由 `services/pgsql-start-local/pgsql-data/` 统一管理；停止 Temporal 不会影响 PostgreSQL。
