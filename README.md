# 代码方舟 · Code Ark

面向 **AI Agent 依赖和个人自建** 的 Docker Compose 服务模板。按项目需要启动 PostgreSQL、Redis、Milvus、Temporal 等服务，用原生 SDK 或 API 连接。

[服务目录](./services/README.md) · [快速开始](#快速开始) · [Agent 接入指南](./workspace/content/services/00-快速上手与一键启动.md) · [English](./README.en.md)

[![CI](https://github.com/StephenQiu30/code-ark/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/StephenQiu30/code-ark/actions/workflows/ci.yml) [![MIT License](https://img.shields.io/badge/License-MIT-d78958?style=flat-square)](./LICENSE)

<p align="center">
  <img src="./assets/readme/hero.png" width="100%" alt="方舟承载可按需启动的 Docker Compose 服务">
</p>

## 快速开始

安装 Docker 和 Docker Compose v2，以无需 `.env` 的 [Redis](./services/redis-start-local/README.md) 为例。

```bash
git clone https://github.com/StephenQiu30/code-ark.git
cd code-ark/services/redis-start-local
docker compose config --quiet
docker compose up -d --wait
docker compose exec redis redis-cli ping
```

返回 `PONG` 后，宿主机程序可连接 `127.0.0.1:6379`。运行 `docker compose stop` 可停止 Redis，数据保存在服务目录的 `data/`。

## 服务目录

仓库提供 **18 套 Compose 配置和 1 份宿主机工具指南**，覆盖数据库、缓存、向量检索、消息队列、工作流、对象存储和监控。模板的默认端口与依赖集中记录在 [服务索引](./services/README.md)。已有实例可参考[迁移说明](./services/README.md#从旧根目录布局迁移)。

## Agent 与个人自建

- **Agent 接入**。先按服务 README 启动并验证依赖。宿主机上的 Agent 使用发布端口，加入同一 Docker 网络的容器可直接使用服务名和容器端口，例如 `redis:6379`。
- **个人自建**。按服务 README 配置凭据、存储和上游依赖。回环地址可供本机访问，跨主机访问前按部署环境配置认证、网络访问控制和备份。

[Agent 文档索引](./llms.txt) · [知识库阅读服务](./workspace/README.md)

## 日常使用

在目标服务目录运行 Compose。需要 `.env` 时，首次从 `.env.example` 复制并填写凭据。启动顺序和初始化步骤以服务 README 为准。

```bash
docker compose ps -a
docker compose logs -f
docker compose stop
docker compose down
```

普通 `stop` 和 `down` 保留命名卷和绑定目录。`down -v` 会删除当前项目的命名卷，执行前先核对数据归属与备份。

## 参与贡献

欢迎[提交服务需求](https://github.com/StephenQiu30/code-ark/issues/new)、补充模板或修正文档。[贡献指南](./CONTRIBUTING.md) · [项目结构](./PROJECT.md) · [复用说明](./SHARING.md) · [安全政策](./SECURITY.md)

## License

原创代码、配置和文档采用 [MIT License](./LICENSE)。第三方软件、镜像和 MediaCrawler 遵循各自上游许可。
