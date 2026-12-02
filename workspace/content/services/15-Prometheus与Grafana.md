# Prometheus + Grafana（`monitoring`）

Prometheus 指标采集与 Grafana 可视化监控看板本地组合。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/monitoring-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `monitoring` |
| 模板目录 | `services/monitoring-start-local/` |
| 镜像与版本 | `prom/prometheus:v3.16.0` · `grafana/grafana:13.3.1` |
| Compose 服务名 | `prometheus`、`grafana` |
| 宿主机端口 | Grafana `http://127.0.0.1:13000` · Prometheus `http://127.0.0.1:19090` |
| 容器内地址 | `http://prometheus:9090`（网络 `monitoring-network`） |
| 默认登录账号 | `admin` / `admin` |
| 探针方式 | HTTP `GET http://127.0.0.1:13000/api/health` |

## 启动方式

```bash
cd services/monitoring-start-local
docker compose up -d
```

## 环境变量与持久化

- 可选 `.env`：`GRAFANA_ADMIN_PASSWORD`（未设置时默认 `admin`）。
- Prometheus 抓取配置位于 `prometheus/`，Grafana 预置数据源与看板位于 `grafana/`。
- 数据持久化在命名卷 `prometheus-data` 与 `grafana-data`。
