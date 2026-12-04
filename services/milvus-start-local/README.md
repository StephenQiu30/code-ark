# Milvus Standalone 本地开发环境

[项目首页](../../README.md) · [服务索引](../README.md)

## English Summary

This template runs Milvus Standalone 2.6.27 with a separate etcd 3.5.23 container, local storage, and Woodpecker. Compose waits for etcd to become healthy before starting Milvus. It requires Docker Compose v2 and no `.env` file. The API and built-in WebUI are published on loopback. Ordinary Compose stop and down commands retain the named data volume.

## 服务简介

Milvus 提供向量存储、索引和相似性检索，适用于本地 RAG 和语义搜索联调。etcd 保存集合元数据，向量数据和 Woodpecker 写入日志使用本地存储。Compose 等待 etcd 就绪后再启动 Milvus。

## 组件与端口

| 入口 | 宿主机 | 同一 Compose 网络内 |
| --- | --- | --- |
| Milvus gRPC / REST | `127.0.0.1:19530` / `http://127.0.0.1:19530` | `milvus:19530` / `http://milvus:19530` |
| 内置 WebUI | [http://127.0.0.1:9091/webui/](http://127.0.0.1:9091/webui/) | `http://milvus:9091/webui/` |
| 健康探针 | `http://127.0.0.1:9091/healthz` | `http://milvus:9091/healthz` |

etcd 3.5.23 通过内部 `metadata` 网络向 Milvus 提供 `etcd:2379`，无宿主机映射。其他 Compose 项目的应用容器需加入 `milvus-start-local_default` 网络后才能使用表内的 Milvus 地址。

## 前置条件

- Docker Engine 或 Docker Desktop，含 Docker Compose v2。镜像支持 Linux AMD64 和 ARM64。
- Docker 环境建议配备至少 4 个 CPU 核心和 8 GB 内存，Docker Desktop 需给虚拟机分配至少 8 GB 内存。[Milvus Standalone 官方要求](https://milvus.io/docs/v2.6.x/prerequisite-docker.md)

## 快速启动

从仓库根目录进入 Milvus 服务目录，再运行 Compose。

```bash
cd services/milvus-start-local
docker compose up -d --wait
docker compose ps -a
```

容器达到 `healthy` 后，通过 REST API 列出默认数据库的集合。返回 `code: 0` 即表示请求成功，初次启动时集合列表为空。

```bash
curl --fail --silent --show-error http://127.0.0.1:19530/v2/vectordb/collections/list \
  -H 'Content-Type: application/json' \
  -d '{}'
```

## 配置说明

`milvus.yml` 配置 Milvus 的本地存储和 etcd 地址。`etcd.yml` 配置 etcd 的数据目录和监听地址。两个文件均以只读方式挂载。默认关闭认证，宿主机端口仅绑定 `127.0.0.1`。

### 从内置 etcd 更新

先在原项目目录执行 `docker compose stop milvus`，更新模板后保持原 Compose 项目名，再执行 `docker compose up -d --wait`。独立 etcd 直接使用原 `milvus-data` 卷中的 `/var/lib/milvus/etcd`。原卷还包含向量数据和写入日志。更新前可在停止服务后备份整个卷。

## 持久化与清理

命名卷 `milvus-data` 挂载到 `/var/lib/milvus`，持久化集合元数据、向量数据和写入日志。普通 `stop` 和 `down` 保留命名卷。需要重置时先备份，`docker compose down -v` 会删除当前项目的命名卷及其中的 Milvus 数据。

## 常用命令

```bash
docker compose ps -a
docker compose logs -f etcd milvus
docker compose stop
docker compose down
```
