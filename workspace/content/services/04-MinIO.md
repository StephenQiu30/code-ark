# MinIO（`minio`）

S3 兼容本地对象存储服务，提供 S3 API 与 Web 管理控制台，常用于头像、文档与媒体文件上传联调。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/minio-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `minio` |
| 模板目录 | `services/minio-start-local/` |
| 镜像与版本 | `minio/minio:latest` |
| Compose 服务名 | `minio` |
| 宿主机 API | `http://127.0.0.1:9000` |
| 宿主机 Console | `http://127.0.0.1:9001` |
| 容器内地址 | `http://minio:9000` |
| 探针方式 | HTTP `GET http://127.0.0.1:9000/minio/health/live` |

## 启动方式

```bash
cd services/minio-start-local
test -f .env || cp .env.example .env
# 按下方配置说明填写 .env
docker compose up -d
```

## 环境变量与配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `MINIO_ROOT_USER` | `minio` | 管理员账号 |
| `MINIO_ROOT_PASSWORD` | `your_secure_password_here` | 管理员密码（需 ≥ 8 位） |

## 持久化

- 数据保存在 `data/` 目录；`stop` 与 `down` 均不删除对象数据。
