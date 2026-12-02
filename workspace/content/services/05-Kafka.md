# Kafka + Kafka UI（`kafka`）

Apache Kafka（KRaft 单节点模式，无需 ZooKeeper）与可视化管理界面 Kafka UI 组合。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/kafka-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `kafka` |
| 模板目录 | `services/kafka-start-local/` |
| 镜像与版本 | `apache/kafka:4.4.0` · `provectuslabs/kafka-ui:v0.7.2` |
| Compose 服务名 | `kafka`、`kafka-ui` |
| 宿主机 Broker | `127.0.0.1:9092` |
| 宿主机 UI | `http://127.0.0.1:19000` |
| 容器内 Broker | `kafka:9092` |
| 探针方式 | HTTP `GET http://127.0.0.1:19000` |

## 启动方式

```bash
cd services/kafka-start-local
docker compose up -d
```

## 配置与持久化

- 无需 `.env` 文件，默认无 SASL 认证。
- Broker 数据保存在 `data/` 目录。
- 打开 `http://127.0.0.1:19000` 可直接查看 Topic、Broker 与消费者组状态。
