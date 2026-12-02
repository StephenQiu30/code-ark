# MySQL 8.4（`mysql`）

MySQL 8.4 关系型数据库本地模板，也是 `canal`、`seata`、`xxjob` 等服务的上游依赖底座。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/mysql-start-lcoal/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `mysql` |
| 模板目录 | `services/mysql-start-lcoal/`（保留历史目录拼写） |
| 镜像与版本 | `mysql:8.4.13` |
| Compose 服务名 | `mysql` |
| 宿主机地址 | `127.0.0.1:3306` |
| 容器内地址 | `mysql:3306` |
| 探针方式 | TCP `127.0.0.1:3306` |

## 启动方式

```bash
cd services/mysql-start-lcoal
test -f .env || cp .env.example .env
# 按下方配置说明填写 .env
docker compose up -d
```

## 环境变量与配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `MYSQL_ROOT_PASSWORD` | `change_me_mysql_root_password` | Root 密码 |
| `MYSQL_DATABASE` | `test_db` | 默认业务库 |
| `MYSQL_USER` | `user` | 普通业务用户 |
| `MYSQL_PASSWORD` | `change_me_mysql_password` | 普通用户密码 |
| `TZ` | `Asia/Shanghai` | 容器时区 |

## 初始化与持久化

- 初始化 SQL：放入 `mysql-init/` 目录，仅在空库首次初始化时执行。
- 数据持久化：`mysql-data/` 目录；`stop` 与 `down` 均保留数据。

## 常用验证

在服务目录执行。

```bash
docker compose exec mysql mysqladmin ping -h 127.0.0.1 -u root -p
```
