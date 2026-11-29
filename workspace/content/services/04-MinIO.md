# MinIO（`minio`）

S3 兼容本地对象存储服务，提供 S3 API 与 Web 管理控制台，常用于头像、文档与媒体文件上传联调。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `minio` |
| 模板目录 | `services/minio-start-local/` |
| 镜像与版本 | `minio/minio:latest` |
| 容器名称 | `minio` |
| 宿主机 API | `http://127.0.0.1:9000` |
| 宿主机 Console | `http://127.0.0.1:9001` |
| 容器内地址 | `http://minio:9000` |
| 探针方式 | HTTP `GET http://127.0.0.1:9000/minio/health/live` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up minio
```

### 原生 Compose 启动

```bash
cd services/minio-start-local
cp .env.example .env
docker compose up -d
```

## 环境变量与默认密钥

| 变量名 | `.env.example` 默认值 | 工具箱自动生成规则 | 说明 |
| --- | --- | --- | --- |
| `MINIO_ROOT_USER` | `minio` | 保持 `minio` | 管理员账号 |
| `MINIO_ROOT_PASSWORD` | `your_secure_password_here` | 随机 24 位 Hex 密码 | 管理员密码（需 ≥ 8 位） |

## 持久化

- 数据保存在 `data/` 目录；`stop` 与 `down` 均不删除对象数据。
