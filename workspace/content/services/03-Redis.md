# Redis（`redis`）

Redis 本地缓存与消息实验服务，无需 `.env` 即可直接启动，默认开启 AOF 持久化。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/redis-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `redis` |
| 模板目录 | `services/redis-start-local/` |
| 镜像与版本 | `redis:8.10.3` |
| Compose 服务名 | `redis` |
| 宿主机地址 | `127.0.0.1:6379` |
| 容器内地址 | `redis:6379` |
| 探针方式 | Go 原生 RESP `PING` → `+PONG` |

## 启动方式

```bash
cd services/redis-start-local
docker compose up -d
```

## 配置与默认密钥

- 无需 `.env` 文件。
- 默认无密码认证，监听 `127.0.0.1:6379`。
- 数据持久化：`data/` 目录（AOF 持久化）。

## 常用验证

在服务目录执行。

```bash
docker compose exec redis redis-cli ping
# 预期输出: PONG
```
