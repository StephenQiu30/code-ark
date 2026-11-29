# Canal Server（`canal`）

阿里巴巴开源的 MySQL binlog 增量订阅与消费组件，基于 `mysql` 服务工作。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `canal` |
| 模板目录 | `services/canal-start-local/` |
| 镜像与版本 | `canal/canal-server:v1.1.8` |
| 容器名称 | `canal-start-local` |
| 前置依赖 | `mysql`（需启用 ROW 模式 binlog 并具备复制账号） |
| 宿主机地址 | `127.0.0.1:11111` |
| 容器内地址 | `canal-server:11111` |
| 探针方式 | TCP `127.0.0.1:11111` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up canal
```

工具箱会按依赖先启动 `mysql`，再生成 `.env` 并启动 `canal`。

### 原生 Compose 启动

```bash
cd services/canal-start-local
cp .env.example .env
docker compose up -d
```

## 环境变量与默认密钥

| 变量名 | `.env.example` 默认值 | 工具箱自动生成规则 | 说明 |
| --- | --- | --- | --- |
| `CANAL_MYSQL_ADDRESS` | `mysql:3306` | 保持 `mysql:3306` | MySQL 地址 |
| `CANAL_MYSQL_USER` | `canal` | 保持 `canal` | MySQL 复制账号 |
| `CANAL_MYSQL_PASSWORD` | `change_me_16chars` | 随机 24 位 Hex 密码 | 复制账号密码 |
| `CANAL_FILTER_REGEX` | `.*\\..*` | 保持 `.*\\..*` | 订阅库表正则 |

> 注意：若复用已有 MySQL 实例，请确保 MySQL 中已创建对应的 `CANAL_MYSQL_USER` 并授予 `REPLICATION SLAVE`、`REPLICATION CLIENT`、`SELECT` 权限，且密码与 `.env` 一致。
