# XXL-Job（`xxjob`）

XXL-Job 分布式任务调度中心，基于 MySQL 存储任务元数据与调度日志。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/xxjob-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `xxjob` |
| 模板目录 | `services/xxjob-start-local/` |
| 镜像与版本 | `xuxueli/xxl-job-admin:3.5.0` |
| Compose 服务名 | `xxl-job-admin` |
| 前置依赖 | `mysql`（需先在 MySQL 导入 `tables_xxl_job.sql`） |
| 宿主机地址 | `http://127.0.0.1:18081/xxl-job-admin` |
| 容器内地址 | `http://xxl-job-admin:8080/xxl-job-admin` |
| 默认控制台账号 | `admin` / `123456` |
| 探针方式 | HTTP `GET http://127.0.0.1:18081/xxl-job-admin` |

## 启动方式

```bash
cd services/xxjob-start-local
test -f .env || cp .env.example .env
# 按下方配置说明填写 .env
# 确保 MySQL 已启动且已导入 tables_xxl_job.sql
docker compose up -d
```

## 环境变量与默认密钥

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `MYSQL_HOST` / `MYSQL_PORT` | `host.docker.internal` / `3306` | 目标 MySQL 地址 |
| `MYSQL_DATABASE` | `xxl_job` | XXL-Job 专属库名 |
| `MYSQL_USERNAME` / `MYSQL_PASSWORD` | `root` / `your_mysql_password` | MySQL 账号密码 |
| `XXL_JOB_ACCESS_TOKEN` | `default_token` | 执行器通讯 Token（生产环境务必修改） |
