# Canal Server（`canal`）

阿里巴巴开源的 MySQL binlog 增量订阅与消费组件，基于 `mysql` 服务工作。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/canal-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `canal` |
| 模板目录 | `services/canal-start-local/` |
| 镜像与版本 | `canal/canal-server:v1.1.8` |
| Compose 服务名 | `canal-server` |
| 前置依赖 | `mysql`（需启用 ROW 模式 binlog 并具备复制账号） |
| 宿主机地址 | `127.0.0.1:11111` |
| 容器内地址 | `canal-server:11111` |
| 探针方式 | TCP `127.0.0.1:11111` |

## 启动方式

先启动配置了 ROW binlog 的 [MySQL](02-MySQL.md)，并准备 Canal 的复制账号。

```bash
cd services/canal-start-local
test -f .env || cp .env.example .env
# 按下方配置说明填写 .env
docker compose up -d
```

## 环境变量与配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `CANAL_MYSQL_ADDRESS` | `mysql:3306` | MySQL 地址 |
| `CANAL_MYSQL_USER` | `canal` | MySQL 复制账号 |
| `CANAL_MYSQL_PASSWORD` | `change_me_16chars` | 复制账号密码 |
| `CANAL_FILTER_REGEX` | `.*\\..*` | 订阅库表正则 |

> 注意：若复用已有 MySQL 实例，请确保 MySQL 中已创建对应的 `CANAL_MYSQL_USER` 并授予 `REPLICATION SLAVE`、`REPLICATION CLIENT`、`SELECT` 权限，且密码与 `.env` 一致。
