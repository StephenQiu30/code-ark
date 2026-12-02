# 代码方舟 · Code Ark：Docker Compose 服务模板

<p align="center">
  <img src="./assets/readme/hero.png" width="100%" alt="Code Ark：按需选择本地基础服务，通过 Docker Compose 启动。方舟承载模块化容器的概念插画。">
</p>

<p align="center">
  <a href="https://github.com/StephenQiu30/code-ark/stargazers"><img src="https://img.shields.io/github/stars/StephenQiu30/code-ark?style=flat-square&amp;color=407898" alt="GitHub Stars"></a>
  <a href="https://github.com/StephenQiu30/code-ark/commits/main"><img src="https://img.shields.io/github/last-commit/StephenQiu30/code-ark?style=flat-square&amp;color=407898" alt="最近提交"></a>
  <a href="https://docs.docker.com/compose/"><img src="https://img.shields.io/badge/Docker-Compose-407898?style=flat-square&amp;logo=docker&amp;logoColor=white" alt="Docker Compose"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-d78958?style=flat-square" alt="MIT License"></a>
</p>

**把搭建环境的时间，留给写代码。**

代码方舟（Code Ark）为开发者提供 **18 套可按需选用的 Docker Compose 配置和 1 份宿主机工具指南**，用于搭建 Agent 所依赖的数据库、缓存、检索与工作流服务，也适合个人自建服务。每个服务目录提供配置示例、依赖、连接地址和验证命令。

[English](./README.en.md) · [快速开始](#快速开始) · [Agent 与个人自建](#agent-与个人自建) · [服务目录](./services/README.md) · [参与贡献](#参与贡献)

## 快速开始

需要可用的 Docker Engine 或 Docker Desktop，以及 Docker Compose v2。以 Redis 为例：

```bash
git clone https://github.com/StephenQiu30/code-ark.git
cd code-ark/services/redis-start-local
docker compose config --quiet
docker compose up -d
docker compose exec redis redis-cli ping
```

返回 `PONG` 后，宿主机程序可连接 `127.0.0.1:6379`。用完执行 `docker compose stop`，Redis 数据保存在该服务目录的 `data/`。

## Agent 与个人自建

- **Agent 接入**：先从服务索引选择依赖，再按对应 README 启动和验证。宿主机上的 Agent 使用发布端口。同一 Docker 网络中的 Agent 容器使用服务名和容器端口，例如 `redis:6379`。
- **个人自建**：按服务文档配置凭据和存储。使用默认回环入口可从服务器本机访问，跨主机访问时按实际部署补充网络访问控制、认证与备份。

[Compose 接入指南](./workspace/content/services/00-快速上手与一键启动.md) · [Agent 文档索引](./llms.txt) · [知识库阅读服务](./workspace/README.md)

## 服务目录

数据库、缓存、消息、工作流、向量检索、对象存储和监控均按目录选用。完整清单、默认端口和前置条件统一维护在 [服务索引](./services/README.md)。从旧目录布局升级时先读 [迁移说明](./services/README.md#从旧根目录布局迁移)。

## 日常使用

在选定的服务目录中执行：

```bash
docker compose ps -a
docker compose logs -f
docker compose stop
docker compose up -d
docker compose down
```

有些服务依赖已有数据库或需要初始化脚本，启动顺序以该服务 README 为准。需要 `.env` 时，首次从 `.env.example` 复制并填写凭据。普通 `stop` 和 `down` 会保留数据卷和绑定目录。`down -v` 会删除当前项目的命名卷，使用前先核对数据归属和备份。

## 参与贡献

缺一个你常用的服务？欢迎 [提交需求](https://github.com/StephenQiu30/code-ark/issues/new) 或按 [贡献指南](./CONTRIBUTING.md) 添加模板。修复启动问题、校准文档和分享使用反馈同样有帮助；自动化协作约定见 [AGENTS.md](./AGENTS.md)。

新提交与 PR 标题统一使用 `type(scope): 描述`，scope 必填，例如 `docs(project): 完善项目结构规范`。目录职责见 [PROJECT.md](./PROJECT.md)，公开复用与第三方许可边界见 [SHARING.md](./SHARING.md)；另提供 [安全报告政策](./SECURITY.md) 和 [社区行为准则](./CODE_OF_CONDUCT.md)。

**如果 Code Ark 帮你省下了搭建环境的时间，欢迎 [给项目一个 Star](https://github.com/StephenQiu30/code-ark)。**

## License

仓库原创代码、配置与文档采用 [MIT License](./LICENSE)。第三方软件、镜像及 MediaCrawler 的使用需分别遵循各自上游许可。
