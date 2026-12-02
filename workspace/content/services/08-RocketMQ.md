# RocketMQ（`rocketmq`）

Apache RocketMQ NameServer + Broker + RocketMQ Console 本地组合模板。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/rocketmq-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `rocketmq` |
| 模板目录 | `services/rocketmq-start-local/` |
| 镜像与版本 | `apache/rocketmq:5.5.0` · `styletang/rocketmq-console-ng:latest` |
| 容器名称 | `rocketmq-namesrv`、`rocketmq-broker`、`rocketmq-console` |
| 宿主机端口 | NameServer `15876` · Broker `15909` / `15911` / `15912` · Console `http://127.0.0.1:18180` |
| 容器内地址 | `rmqnamesrv:9876`（网络 `rocketmq-network`） |
| 探针方式 | HTTP `GET http://127.0.0.1:18180` |

## 启动方式

```bash
cd services/rocketmq-start-local
docker compose up -d
```

## 配置与持久化

- 无需 `.env` 文件，Broker 配置位于 `conf/broker.conf`。
- 持久化数据与日志保存在 `data/` 目录。
- 打开 `http://127.0.0.1:18180` 可在 Console 查看 Topic、Producer 与 Consumer 状态。
