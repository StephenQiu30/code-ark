# Seata（`seata`）

Apache Seata 分布式事务服务端与控制台，使用 MySQL 存储全局事务与分支事务元数据。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `seata` |
| 模板目录 | `services/seata-start-local/` |
| 镜像与版本 | `seataio/seata-server:1.8.0.2` |
| 容器名称 | `seata-server` |
| 前置依赖 | `mysql`（需在 MySQL 初始化 `seata` 数据库与元数据表） |
| 宿主机端口 | Console `http://127.0.0.1:7091` · TC Server `127.0.0.1:8091` |
| 容器内地址 | `seata-server:8091` |
| 默认控制台账号 | `seata` / `seata` |
| 探针方式 | HTTP `GET http://127.0.0.1:7091` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up seata
```

### 原生 Compose 启动

```bash
cd services/seata-start-local
cp .env.example .env
docker compose up -d
```

## 环境变量与默认配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `MYSQL_HOST` / `MYSQL_PORT` | `host.docker.internal` / `3306` | 目标 MySQL 地址 |
| `MYSQL_DATABASE` | `seata` | Seata 元数据数据库 |
| `MYSQL_USERNAME` / `MYSQL_PASSWORD` | `root` / `your_mysql_password` | MySQL 账号密码 |

- 服务端配置文件位于 `seata-config/`。
