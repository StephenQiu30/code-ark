# 项目结构规范

本文件定义 Code Ark 的目录职责和新增文件位置。当前仓库已交付 **18 套 Docker Compose 配置 + 1 份宿主机工具指南 + `workspace/` 知识库阅读服务**；新一代“环境配置一键启动工具箱”正在按 Go 单二进制 CLI + 内置 Web 控制台重新设计，尚未开始业务代码实施。

English Summary: Keep Compose templates together under `services/`, and keep all project documentation under `workspace/content/` as the single source of truth. The redesigned one-click environment toolbox will live under `cmd/`, `internal/`, and `web/` (planned, not yet implemented). Runtime secrets, data, caches, and build outputs stay outside source control.

## 当前根目录

```text
code-ark/
├── README.md / README.en.md       # 中英文产品介绍、获取方式与服务索引
├── llms.txt                      # 可引用的项目事实与权威文档检索入口
├── AGENTS.md                     # 人工与自动化协作规则
├── PROJECT.md                    # 本文件：结构与职责
├── CONTRIBUTING.md               # 贡献、提交与验证流程
├── SHARING.md                    # 公开复用、共享与第三方边界
├── LICENSE                       # 现有 MIT 许可证
├── SECURITY.md                   # 安全问题报告政策
├── CODE_OF_CONDUCT.md            # 社区行为准则
├── .gitignore                    # 秘密、运行数据及缓存排除
├── .gitattributes                # 文本与 LF 规则
├── .editorconfig                 # 编辑器默认格式
├── .gitmessage                   # 可选本地提交模板
├── .github/
│   ├── repository-metadata.json  # 公开介绍、topics 及增量 label 定义
│   ├── PULL_REQUEST_TEMPLATE.md
│   └── ISSUE_TEMPLATE/           # 问题、功能建议与安全政策入口
├── assets/readme/                # 项目首页静态素材
├── go.mod / embed.go             # Go 模块定义与白名单内嵌 services/ 模板
├── cmd/codeark/                  # CLI 入口（含内置 web/dist）
├── internal/                     # Go 核心包（catalog/preflight/probe/runtime/server）
├── web/                          # React + Tailwind Web 控制台源码
├── services/                     # 18 套 Compose 配置、1 份宿主机指南与统一索引
└── workspace/                    # 知识库阅读服务（Next.js + Fumadocs）
    └── content/                  # 唯一文档真源：需求、设计、PRD、计划、调研与模板
```

完整服务表唯一维护在 [services/README.md](services/README.md)，根 README 只提供快速开始与索引入口。所有服务都在 `services/` 下，保留 `mysql-start-lcoal`、`rabbitmq-start-lcoal` 的历史名称。

## 文件应放在哪里

| 内容 | 位置与维护边界 |
| --- | --- |
| 快速开始、服务索引入口 | 根 README；中英文同步 |
| 项目事实与常见问题 | `workspace/content/faq.md`；日期、平台与验收证据保持一致 |
| 机器可读检索入口 | 根 `llms.txt`；指向已有事实与文档，不替代文档或承诺收录 |
| 公开发行说明 | `workspace/content/releases/`；区分源码预览、镜像和已验收安装包 |
| 仓库展示与标签 | `.github/repository-metadata.json`；描述、homepage、topics 与增量 labels，不包含凭据 |
| 完整服务表、默认端口与目录迁移 | `services/README.md`，集中维护，根 README 和本文不复制清单 |
| 提交流程与质量要求 | `CONTRIBUTING.md`；`AGENTS.md` 引用并补充执行规则 |
| 结构规范 | `PROJECT.md`，实际新增/移动路径必须同步 |
| 许可、共享、安全与社区 | 根对应专用文件，不散落在服务目录中 |
| 服务 Compose、配置、SQL、脚本、补丁 | `services/<service>-start-local/`，按已有命名；必要子目录如 `config/`、`scripts/`、`init/` 按需要创建 |
| 首页图片 | `assets/readme/`；不放含秘密或个人路径的截图 |
| 原始需求与确认记录 | `workspace/content/requirement/` |
| 技术合同、状态机与接口 | `workspace/content/design/` |
| 用户故事与验收 | `workspace/content/prd/`，每份唯一来源 design |
| 实施步骤与验证任务 | `workspace/content/plan/`，每份唯一来源 PRD |
| 有日期的调研与外部证据 | `workspace/content/research/`；采纳的决策再写入 design |
| 文档模板 | `workspace/content/templates/`；入口由各 `00-*导航.md` 维护 |

新服务最低布局如下；只创建确实需要的初始化和配置目录，不强制给所有服务加脚本。

```text
services/<service>-start-local/
├── docker-compose.yml
├── README.md
├── .env.example       # 使用环境变量时必需；不提交真实 .env
└── ...                # 当前服务专属配置、初始化或构建文件
```

## 规划中的一键工具箱布局（尚未创建）

新一代“环境配置一键启动工具箱”采用 **Go 单二进制 CLI + 内置 Web 控制台** 架构，规划目录如下（待设计定稿并授权实施后创建）：

```text
cmd/codeark/          # CLI 入口（如 up/down/status/serve）与嵌入 Web 静态资源
internal/             # Docker/Compose 预检、依赖编排、.env 生成、建库初始化、Go 原生探针（TCP/HTTP/SQL/Redis）、Web API
web/                  # React + Tailwind + shadcn Web 控制台源码（构建后 embed 进 Go 二进制）
```

## 源码、生成物与运行数据边界

- `services/` 下各服务目录是权威 Compose 模板来源；工具箱只读内置或引用模板，不修改原目录或打包真实 `.env`、数据、日志。
- 工具箱运行时工作目录与配置数据位于源码仓库之外（如 `~/.code-ark`），不得将源码目录作为默认运行目录。
- 构建输出（`bin/`、`dist/`、`web/dist/`）、本地依赖缓存（`node_modules/`）与本机 `.env`、数据、日志均不提交 Git。

## 结构变更规则

新增目录先确定归属，优先复用现有位置。目录移动必须说明路径、挂载和数据迁移影响，保留兼容或提供明确迁移方案。结构变更同时更新本文件、相关导航/README；涉及工具箱设计时先同步 design，再同步其唯一 PRD 和 Plan。
