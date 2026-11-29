# MySQL 8.4（`mysql`）

MySQL 8.4 关系型数据库本地模板，也是 `canal`、`seata`、`xxjob` 等服务的上游依赖底座。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `mysql` |
| 模板目录 | `services/mysql-start-lcoal/`（保留历史目录拼写） |
| 镜像与版本 | `mysql:8.4.13` |
| 容器名称 | `mysql-start-dev` |
| 宿主机地址 | `127.0.0.1:3306` |
| 容器内地址 | `mysql:3306` |
| 探针方式 | TCP `127.0.0.1:3306` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up mysql
```

### 原生 Compose 启动

```bash
cd services/mysql-start-lcoal
cp .env.example .env
docker compose up -d
```

## 环境变量与默认密钥

| 变量名 | `.env.example` 默认值 | 工具箱自动生成规则 | 说明 |
| --- | --- | --- | --- |
| `MYSQL_ROOT_PASSWORD` | `change_me_mysql_root_password` | 随机 24 位 Hex 密码 | Root 密码 |
| `MYSQL_DATABASE` | `test_db` | 保持 `test_db` | 默认业务库 |
| `MYSQL_USER` | `user` | 保持 `user` | 普通业务用户 |
| `MYSQL_PASSWORD` | `change_me_mysql_password` | 随机 24 位 Hex 密码 | 普通用户密码 |
| `TZ` | `Asia/Shanghai` | 保持 `Asia/Shanghai` | 容器时区 |

## 初始化与持久化

- 初始化 SQL：放入 `mysql-init/` 目录，仅在空库首次初始化时执行。
- 数据持久化：`mysql-data/` 目录；`stop` 与 `down` 均保留数据。

## 常用验证

```bash
docker exec -it mysql-start-dev mysqladmin ping -h 127.0.0.1 -u root -p
```
