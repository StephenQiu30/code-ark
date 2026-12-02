# RabbitMQ（`rabbitmq`）

RabbitMQ（带 Management Web 控制台）本地 AMQP 消息队列模板。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/rabbitmq-start-lcoal/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `rabbitmq` |
| 模板目录 | `services/rabbitmq-start-lcoal/`（保留历史目录拼写） |
| 镜像与版本 | `rabbitmq:4.4.0-management-alpine` |
| 容器名称 | `rabbitmq-start-dev` |
| 宿主机 AMQP | `amqp://127.0.0.1:5672` |
| 宿主机控制台 | `http://127.0.0.1:15672` |
| 容器内地址 | `amqp://rabbitmq:5672` |
| 探针方式 | HTTP `GET http://127.0.0.1:15672` |

## 启动方式

```bash
cd services/rabbitmq-start-lcoal
test -f .env || cp .env.example .env
# 按下方配置说明填写 .env
docker compose up -d
```

## 环境变量与配置

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `RABBITMQ_DEFAULT_USER` | `admin` | 控制台与 AMQP 默认用户 |
| `RABBITMQ_DEFAULT_PASS` | `change_me_rabbitmq_password` | 默认登录密码 |

## 持久化

- 数据保存在 `rabbitmq-data/` 目录；`stop` 与 `down` 均保留消息队列元数据与持久化消息。
