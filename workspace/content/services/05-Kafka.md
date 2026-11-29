# Kafka + Kafka UI（`kafka`）

Apache Kafka（KRaft 单节点模式，无需 ZooKeeper）与可视化管理界面 Kafka UI 组合。

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `kafka` |
| 模板目录 | `services/kafka-start-local/` |
| 镜像与版本 | `apache/kafka:4.4.0` · `provectuslabs/kafka-ui:v0.7.2` |
| 容器名称 | `kafka`、`kafka-ui` |
| 宿主机 Broker | `127.0.0.1:9092` |
| 宿主机 UI | `http://127.0.0.1:19000` |
| 容器内 Broker | `kafka:9092` |
| 探针方式 | HTTP `GET http://127.0.0.1:19000` |

## 启动方式

### 一键启动（推荐）

```bash
./bin/codeark up kafka
```

### 原生 Compose 启动

```bash
cd services/kafka-start-local
docker compose up -d
```

## 配置与持久化

- 无需 `.env` 文件，默认无 SASL 认证。
- Broker 数据保存在 `data/` 目录。
- 打开 `http://127.0.0.1:19000` 可直接查看 Topic、Broker 与消费者组状态。
