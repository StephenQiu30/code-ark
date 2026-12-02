# Elastic Stack（`elastic`）

Elasticsearch 9.3.0（含 IK 中文分词）+ Logstash + Kibana 本地全文检索与日志分析栈。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/elastic-start-local/README.md)

## 基本信息

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `elastic` |
| 模板目录 | `services/elastic-start-local/` |
| 镜像与版本 | `ES 9.3.0` + `IK 9.3.0` · `Kibana 9.3.0` · `Logstash 9.3.0` |
| 容器名称 | `es-local-dev`、`kibana-local-dev`、`kibana-local-settings`、`logstash-local-dev` |
| 资源要求 | Docker 虚拟机内存 **≥ 6 GB** |
| 宿主机端口 | ES `http://127.0.0.1:9200` · Kibana `http://127.0.0.1:5601` · Logstash Beats `5044`（另暴露 `5000` / `9600`） |
| 容器内地址 | `http://elasticsearch:9200` |
| 探针方式 | HTTP `GET http://127.0.0.1:9200` |

## 启动方式

```bash
# 在服务目录执行预检与构建脚本
cd services/elastic-start-local
./start.sh
```

## 环境变量与默认密钥

| 变量名 | `.env.example` 默认值 | 说明 |
| --- | --- | --- |
| `ES_LOCAL_PASSWORD` | `change_me_elastic_password` | `elastic` 超级用户密码 |
| `KIBANA_LOCAL_PASSWORD` | `change_me_kibana_system_password` | `kibana_system` 内部账号密码 |
| `KIBANA_ENCRYPTION_KEY` | `change-this-to-a-32-plus-char-encryption-key` | Kibana 加密密钥（≥ 32 位） |
| `ELASTIC_STACK_MIN_DOCKER_MEMORY_GB` | `6` | 最低 Docker 内存检查阈值 |

## 持久化

- 使用命名卷：`dev-elasticsearch`、`dev-elasticsearch-plugins`、`dev-kibana`、`dev-logstash`。
