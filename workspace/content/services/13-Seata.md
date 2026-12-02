# Seata（`seata`）

Apache Seata 分布式事务服务端与控制台，使用 MySQL 存储全局事务与分支事务元数据。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/seata-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `seata` |
| 模板目录 | `services/seata-start-local/` |
| 镜像与版本 | `seataio/seata-server:1.8.0.2` |
| Compose 服务名 | `seata-server` |
| 前置依赖 | `mysql`（需在 MySQL 初始化 `seata` 数据库与元数据表） |
| 宿主机端口 | Console `http://127.0.0.1:7091` · TC Server `127.0.0.1:8091` |
| 容器内地址 | `seata-server:8091` |
| 默认控制台账号 | `seata` / `seata` |
| 探针方式 | HTTP `GET http://127.0.0.1:7091` |

## 启动方式

先按服务 README 准备可访问的 MySQL 和 Seata 元数据表。

```bash
cd services/seata-start-local
test -f .env || cp .env.example .env
# 按下方配置说明填写 .env
docker compose up -d
```

## 环境变量与默认配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `MYSQL_HOST` / `MYSQL_PORT` | `host.docker.internal` / `3306` | 目标 MySQL 地址 |
| `MYSQL_DATABASE` | `seata` | Seata 元数据数据库 |
| `MYSQL_USERNAME` / `MYSQL_PASSWORD` | `root` / `your_mysql_password` | MySQL 账号密码 |

- 服务端配置文件位于 `seata-config/`。
