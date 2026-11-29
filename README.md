# 代码方舟 · Code Ark：本地 Docker 开发环境工作箱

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

代码方舟（Code Ark）致力于成为开箱即用的本地 Docker 开发环境一键启动工具箱。项目当前已提供 **17 套可独立使用的 Docker Compose 配置、1 份宿主机工具指南**以及基于 Next.js + Fumadocs 的 [`workspace/`](./workspace/README.md) 知识库阅读服务；新一代 **Go 单二进制 CLI + 内置 Web 控制台** 正在按新架构重新设计。

[English](./README.en.md) · [获取与状态](#获取与状态) · [快速开始](#快速开始) · [服务目录](#服务目录) · [常见问题](./workspace/content/faq.md) · [参与贡献](#参与贡献)

## 获取与状态

最新：[v0.1.0-alpha.1 历史发布说明](./workspace/content/releases/v0.1.0-alpha.1.md)。

| 使用方式 | 入口 | 当前范围 |
| --- | --- | --- |
| 一键工具箱（Go + Web） | 下方[快速一键启动](#快速开始)与[上手指南](./workspace/content/services/00-快速上手与一键启动.md) | 支持 `codeark serve` Web 控制台与 CLI 一键编排、`.env` 生成及原生探针 |
| Docker Compose | 下方 [Compose 手动启动](#compose-手动启动)与[服务索引](./services/README.md) | 可直接按各服务文档使用 |
| 知识库阅读服务 | [workspace/README.md](./workspace/README.md) | 基于 Next.js + Fumadocs 发布 `workspace/content/` 文档 |

> 历史基于 Tauri 2 的桌面工作箱源码预览已归档移除，[常见问题及项目事实](./workspace/content/faq.md)、[桌面与依赖预设验证](./workspace/content/research/08-桌面全局消息与预设启动验证.md)与[其余预设验证](./workspace/content/research/09-其余预设真实启动验证.md)保留作为前期调研与基线参考。

## 工具箱核心能力

- **单命令 / 内置 Web 一键启动**：提供 Go 单二进制 CLI 与内置 Web 控制台（`127.0.0.1:1231`），无需桌面客户端签名公证，跨平台开箱即用。
- **环境预检与依赖编排**：自动检查 Docker、Compose v2 与端口占用，按依赖顺序编排服务、自动生成安全随机 `.env` 凭据并保留已有配置。
- **原生轻量探针与连接指引**：使用 Go 原生 TCP / HTTP / Redis 探针确认后台真实就绪，提供实时日志与一键复制的连接地址。
- **非破坏性与数据安全**：运行目录默认位于 `~/.code-ark/services/`，与源码隔离，不覆盖已有 `.env` 或执行全局清理。

各服务的独立详细配置与默认密钥见知识库 [服务与一键启动](./workspace/content/services/00-快速上手与一键启动.md) 分组；完整技术资料见[知识库索引](./workspace/content/index.mdx)。

## 快速开始

### 方式一：工具箱一键启动（推荐）

需要 **Docker Engine / Docker Desktop（含 Compose v2+）** 与 **Go 1.24+**（如修改前端另需 Node.js 24 + pnpm）：

```bash
git clone https://github.com/StephenQiu30/code-ark.git
cd code-ark
go build -o bin/codeark ./cmd/codeark

# 1) 启动内置 Web 控制台（浏览器访问 http://127.0.0.1:1231）
./bin/codeark serve

# 2) 或直接使用 CLI 一键启动场景 / 单个服务
./bin/codeark preflight            # 检查 Docker 与端口占用
./bin/codeark up backend-mysql     # 一键启动 mysql + redis + minio
./bin/codeark up redis             # 一键启动单个服务并探测就绪
./bin/codeark status               # 查看运行与探针状态
./bin/codeark stop backend-mysql   # 停止服务（保留数据）
```

更多命令、7 大场景预设与 `.env` 自动生成规则详见 [快速上手与一键启动](./workspace/content/services/00-快速上手与一键启动.md)。

### Compose 手动启动

也可以直接进入任意服务目录运行原生 `docker compose`（以无需 `.env` 的 Redis 为例）：

```bash
cd services/redis-start-local
docker compose up -d
docker compose exec redis redis-cli ping
```

看到 `PONG`，就可以让本机应用连接 `127.0.0.1:6379`。用完运行 `docker compose stop`；Redis 的 AOF 数据保存在当前目录的 `data/` 中。

> 其他服务可能需要 `.env`、初始化 SQL 或已有数据库。每个目录的 README 和知识库 [服务与一键启动](./workspace/content/services/00-快速上手与一键启动.md) 下的对应服务文档都说明了启动条件与默认凭据。

## 服务目录

完整服务清单、默认端口与启动前置条件统一维护在 [services/README.md](./services/README.md)。数据库、缓存、消息、工作流、搜索、存储和监控均按目录选择，不需要启动整套环境。

```text
services/    # 17 套 Compose 配置与 1 份宿主机工具指南
```

已有克隆升级目录布局前，请先阅读 [迁移说明](./services/README.md#从旧根目录布局迁移)，保留本机配置和数据。

## 日常使用

在选定的服务目录中运行：

```bash
docker compose ps -a           # 容器状态，包括一次性初始化任务
docker compose logs -f        # 查看日志
docker compose stop           # 停止容器
docker compose up -d          # 再次启动
docker compose down           # 移除当前项目容器和网络
```

需要 `.env` 的服务，**首次**复制 `.env.example` 并填写自己的配置；已有 `.env` 时保留它。PowerShell 可使用 `Copy-Item .env.example .env`。密码、Token、API Key 不应提交到 Git。

<details>
<summary><strong>数据会保留吗？容器里的应用连接哪个地址？</strong></summary>

- `stop` 和普通 `down` 不删除持久化目录或命名卷。`down -v` 会删除本项目命名卷，不会删除宿主机绑定目录，也不会清空外部数据库。
- 宿主机应用使用发布端口；容器里的 `localhost` 指向容器自己，应按服务 README 使用服务名、容器端口或宿主机入口。
- Temporal 复用 `pgsql-start-local`，先启动 PostgreSQL。Canal 复用 MySQL，需启用 ROW binlog 并配置复制账号；Seata、XXL-Job 需要可访问的 MySQL 和对应表结构。
- Nacos 使用固定名称命名卷 `nacos-start-local-data`，由 Compose 创建，并未声明为外部卷；`down -v` 会请求删除该卷，清理前核对归属与数据。详情见其 README。
- Elastic Stack 建议通过 `./start.sh` 启动。脚本要求 Docker 虚拟机至少有 6 GB 内存，Windows 下使用 WSL / 兼容 Shell。

</details>

这些配置面向本地开发与学习。生产部署需结合实际环境补充认证、TLS、备份、高可用与容量规划；镜像、端口与依赖版本以各服务 Compose 和文档为准。

## 参与贡献

缺一个你常用的服务？欢迎 [提交需求](https://github.com/StephenQiu30/code-ark/issues/new) 或按 [贡献指南](./CONTRIBUTING.md) 添加模板。修复启动问题、校准文档和分享使用反馈同样有帮助；自动化协作约定见 [AGENTS.md](./AGENTS.md)。

新提交与 PR 标题统一使用 `type(scope): 描述`，scope 必填，例如 `docs(project): 完善项目结构规范`。目录职责见 [PROJECT.md](./PROJECT.md)，公开复用与第三方许可边界见 [SHARING.md](./SHARING.md)；另提供 [安全报告政策](./SECURITY.md) 和 [社区行为准则](./CODE_OF_CONDUCT.md)。

**如果 Code Ark 帮你省下了搭建环境的时间，欢迎 [给项目一个 Star](https://github.com/StephenQiu30/code-ark)。** 收藏这份工具箱，下次搭建新项目时可以直接回来找需要的服务。

## License

仓库原创代码、配置与文档采用 [MIT License](./LICENSE)。第三方软件、镜像及 MediaCrawler 的使用需分别遵循各自上游许可。
