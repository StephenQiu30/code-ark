# Milvus Standalone 本地开发环境

[项目首页](../../README.md) · [服务索引](../README.md)

## English Summary

This template runs Milvus Standalone 2.6.27 with embedded etcd, local storage, and Woodpecker. It requires Docker Compose v2 and no `.env` file. The API and built-in WebUI are published on loopback. Stop or remove the container with ordinary Compose commands to keep the named data volume.

## 服务简介

Milvus 提供向量存储、索引和相似性检索，适用于本地 RAG 和语义搜索联调。单容器内运行内置 etcd，向量数据和 Woodpecker 写入日志使用本地存储。

## 组件与端口

| 入口 | 宿主机 | 同一 Compose 网络内 |
| --- | --- | --- |
| Milvus gRPC / REST | `127.0.0.1:19530` / `http://127.0.0.1:19530` | `milvus:19530` / `http://milvus:19530` |
| 内置 WebUI | [http://127.0.0.1:9091/webui/](http://127.0.0.1:9091/webui/) | `http://milvus:9091/webui/` |
| 健康探针 | `http://127.0.0.1:9091/healthz` | `http://milvus:9091/healthz` |

内置 etcd 仅监听 Milvus 容器内的回环地址。其他 Compose 项目的应用容器需加入 `milvus-start-local_default` 网络后才能使用表内的容器地址。

## 前置条件

- Docker Engine 或 Docker Desktop，含 Docker Compose v2。镜像支持 Linux AMD64 和 ARM64。
- Docker 环境建议配备至少 4 个 CPU 核心和 8 GB 内存，Docker Desktop 需给虚拟机分配至少 8 GB 内存。[Milvus Standalone 官方要求](https://milvus.io/docs/v2.6.x/prerequisite-docker.md)

## 快速启动

在仓库根目录使用工具箱，Web 控制台也可从服务列表启动 Milvus Standalone。

```bash
./bin/codeark up milvus
```

也可以使用原生 Compose。

```bash
cd services/milvus-start-local
docker compose up -d
docker compose ps -a
```

容器达到 `healthy` 后，通过 REST API 列出默认数据库的集合。返回 `code: 0` 即表示请求成功，初次启动时集合列表为空。

```bash
curl --fail --silent --show-error http://127.0.0.1:19530/v2/vectordb/collections/list \
  -H 'Content-Type: application/json' \
  -d '{}'
```

## 配置说明

直接使用模板即可启动。容器以 Standalone 模式运行，`milvus.yml` 和 `etcd.yml` 分别配置 Milvus 本地存储与内置 etcd，两者均只读挂载。默认关闭认证，宿主机端口仅绑定 `127.0.0.1`。

## 持久化与清理

命名卷 `milvus-data` 挂载到 `/var/lib/milvus`，持久化集合元数据、向量数据和写入日志。普通 `stop` 和 `down` 保留命名卷。需要重置时先备份，`docker compose down -v` 会删除当前项目的命名卷及其中的 Milvus 数据。

## 常用命令

```bash
docker compose ps -a
docker compose logs -f milvus
docker compose stop
docker compose down
```
