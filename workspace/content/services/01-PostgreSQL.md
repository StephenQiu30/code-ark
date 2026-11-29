# PostgreSQL 18（`pgsql`）

PostgreSQL 18 关系型数据库本地模板，支持 SQL 初始化脚本与持久化数据卷，也是 `temporal` 的上游依赖底座。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `pgsql` |
| 模板目录 | `services/pgsql-start-local/` |
| 镜像与版本 | `postgres:18.6` |
| 容器名称 | `pgsql-start-dev` |
| 宿主机地址 | `127.0.0.1:5432` |
| 容器内地址 | `pgsql-start-dev:5432`（网络 `pgsql-start-local_default`） |
| 探针方式 | TCP `127.0.0.1:5432` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up pgsql
```

首次启动会在 `~/.code-ark/services/pgsql-start-local/.env` 自动生成随机密码（不会覆盖已有 `.env`）。

### 原生 Compose 启动

```bash
cd services/pgsql-start-local
cp .env.example .env
docker compose up -d
```

## 环境变量与默认密钥

| 变量名 | `.env.example` 默认值 | 工具箱自动生成规则 | 说明 |
| --- | --- | --- | --- |
| `PGSQL_DATABASE` | `test_db` | 保持 `test_db` | 默认初始化数据库 |
| `PGSQL_USER` | `user` | 保持 `user` | 数据库用户名 |
| `PGSQL_PASSWORD` | `change_me_pgsql_password` | 随机 24 位 Hex 密码 | 数据库密码 |
| `TZ` | `Asia/Shanghai` | 保持 `Asia/Shanghai` | 容器时区 |

## 初始化与持久化

- 初始化 SQL：放入 `pgsql-init/` 目录（首次空库初始化时执行）。
- 数据持久化：`pgsql-data/` 绑定目录；`stop` 与 `down` 均保留数据。

## 常用验证

```bash
docker exec -it pgsql-start-dev pg_isready -U user -d test_db
```
