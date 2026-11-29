# Temporal + UI（`temporal`）

Temporal 持久化工作流引擎与 Web UI，复用 `pgsql` 服务作为持久化存储。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `temporal` |
| 模板目录 | `services/temporal-start-local/` |
| 镜像与版本 | `temporalio/server:1.32.2` · `temporalio/admin-tools:1.32.2` · `temporalio/ui:2.58.1` |
| 容器名称 | `temporal-schema-setup-start-dev`、`temporal-start-dev`、`temporal-namespace-setup-start-dev`、`temporal-ui-start-dev` |
| 前置依赖 | `pgsql`（需先启动 `pgsql-start-dev`，共享外部网络 `pgsql-start-local_default`） |
| 宿主机端口 | gRPC `127.0.0.1:7233` · Web UI `http://127.0.0.1:18080` |
| 容器内地址 | `temporal:7233` |
| 探针方式 | HTTP `GET http://127.0.0.1:18080` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up temporal
```

工具箱会先启动 `pgsql`，再启动 `temporal`。

### 原生 Compose 启动

```bash
# 1. 先启动 PostgreSQL
cd services/pgsql-start-local && docker compose up -d
# 2. 启动 Temporal（首次需确保 .env 中 PGSQL_USER/PGSQL_PASSWORD 与 PG 一致）
cd ../temporal-start-local
cp .env.example .env
docker compose up -d
```

## 环境变量与默认配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `TEMPORAL_VERSION` / `TEMPORAL_UI_VERSION` | `1.32.2` / `2.58.1` | Server 与 Schema 初始化工具版本 |
| `PGSQL_DOCKER_NETWORK` | `pgsql-start-local_default` | 外部 PostgreSQL 网络名 |
| `TEMPORAL_POSTGRES_HOST` | `pgsql-start-dev` | PostgreSQL 容器主机名 |
| `PGSQL_USER` / `PGSQL_PASSWORD` | `user` / `your_existing_pgsql_password_here` | 复用 PostgreSQL 账号密码（必填） |
| `TEMPORAL_NAMESPACE` | `default` | 默认创建的 Namespace（保留期 3 天） |

## 初始化与持久化

- 启动顺序：`temporal-schema-setup`（创建 `temporal` 与 `temporal_visibility` 双库并迁移 Schema）→ `temporal` → `temporal-namespace-setup` → `temporal-ui`。
- 数据持久化由 `services/pgsql-start-local/pgsql-data/` 统一管理；停止 Temporal 不会影响 PostgreSQL。
