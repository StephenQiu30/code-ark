# PostgreSQL 18（`pgsql`）

PostgreSQL 18 关系型数据库本地模板，支持 SQL 初始化脚本与持久化数据卷，也是 `temporal` 的上游依赖底座。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/pgsql-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `pgsql` |
| 模板目录 | `services/pgsql-start-local/` |
| 镜像与版本 | `postgres:18.6` |
| Compose 服务名 | `postgres` |
| 宿主机地址 | `127.0.0.1:5432` |
| 容器内地址 | `postgres:5432`（网络 `pgsql-start-local_default`，兼容 `pgsql-start-dev:5432`） |
| 探针方式 | TCP `127.0.0.1:5432` |

## 启动方式

```bash
cd services/pgsql-start-local
test -f .env || cp .env.example .env
# 按下方配置说明填写 .env
docker compose up -d
```

## 环境变量与配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `PGSQL_DATABASE` | `test_db` | 默认初始化数据库 |
| `PGSQL_USER` | `user` | 数据库用户名 |
| `PGSQL_PASSWORD` | `change_me_pgsql_password` | 数据库密码 |
| `TZ` | `Asia/Shanghai` | 容器时区 |

## 初始化与持久化

- 初始化 SQL：放入 `pgsql-init/` 目录（首次空库初始化时执行）。
- 数据持久化：`pgsql-data/` 绑定目录；`stop` 与 `down` 均保留数据。

## 常用验证

在服务目录执行。

```bash
docker compose exec postgres pg_isready -U user -d test_db
```
