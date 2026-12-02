# Milvus Standalone（`milvus`）

Milvus 用于本地向量存储、索引和相似性检索，适合 RAG 和语义搜索联调。模板在同一容器内运行 Milvus 与内置 etcd，使用本地存储保存向量数据和 Woodpecker 写入日志。 [服务 README 与配置](https://github.com/StephenQiu30/code-ark/blob/main/services/milvus-start-local/README.md)

| 项目 | 说明 |
| --- | --- |
| 服务 ID | `milvus` |
| 模板目录 | `services/milvus-start-local/` |
| 镜像 | `milvusdb/milvus:v2.6.27`（AMD64 / ARM64） |
| 宿主机 gRPC / REST | `127.0.0.1:19530` / `http://127.0.0.1:19530` |
| 同一网络内的 REST 地址 | `http://milvus:19530` |
| 内置 WebUI | [http://127.0.0.1:9091/webui/](http://127.0.0.1:9091/webui/) |
| 就绪探针 | `GET http://127.0.0.1:9091/healthz` |

## 启动与验证

从仓库根目录进入 Milvus 服务目录，再运行 Compose。

```bash
cd services/milvus-start-local
docker compose up -d
docker compose ps -a
```

容器达到 `healthy` 后，以下 REST 请求应返回 `code: 0`。

```bash
curl --fail --silent --show-error http://127.0.0.1:19530/v2/vectordb/collections/list \
  -H 'Content-Type: application/json' \
  -d '{}'
```

## 配置与持久化

启动无需 `.env`，默认关闭认证，宿主机端口绑定在 `127.0.0.1`。Docker Desktop 虚拟机需分配至少 8 GB 内存。

命名卷 `milvus-data` 持久化集合元数据、向量数据与写入日志。普通 `stop` 和 `down` 保留数据。
