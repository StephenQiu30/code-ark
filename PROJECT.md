# 项目结构规范

本文件定义 Code Ark 的目录职责和新增文件位置。当前仓库已交付 **18 套 Docker Compose 配置 + 1 份宿主机工具指南 + `workspace/` 知识库阅读服务**。Compose 服务面向 Agent 依赖、本地开发和个人自建。

English Summary: Keep Compose templates together under `services/`, and keep all project documentation under `workspace/content/` as the single source of truth. Docker Compose manages service instances. Runtime secrets, data, caches, and build outputs stay outside source control.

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
│   └── workflows/ci.yml          # Compose 与知识库校验
├── assets/readme/                # 项目首页静态素材
├── services/                     # 18 套 Compose 配置、1 份宿主机指南与统一索引
└── workspace/                    # 知识库阅读服务（Next.js + Fumadocs）
    └── content/                  # 知识库正文：服务指南、需求、设计、验收与计划
```

完整服务表唯一维护在 [services/README.md](services/README.md)，根 README 只提供快速开始与索引入口。所有服务都在 `services/` 下，保留 `mysql-start-lcoal`、`rabbitmq-start-lcoal` 的历史名称。

## 文件应放在哪里

| 内容 | 位置与维护边界 |
| --- | --- |
| 快速开始、服务索引入口 | 根 README；中英文同步 |
| 项目事实与常见问题 | `workspace/content/faq.md`；日期、平台与验收证据保持一致 |
| 机器可读检索入口 | 根 `llms.txt`；指向已有事实与文档，不替代文档或承诺收录 |
| 自动校验 | `.github/workflows/ci.yml` |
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
| 文档模板 | `workspace/content/templates/`；入口由各 `00-*导航.md` 维护 |

新服务最低布局如下；只创建确实需要的初始化和配置目录，不强制给所有服务加脚本。

```text
services/<service>-start-local/
├── docker-compose.yml
├── README.md
├── .env.example       # 使用环境变量时必需；不提交真实 .env
└── ...                # 当前服务专属配置、初始化或构建文件
```

## 源码、生成物与运行数据边界

- 在选定服务目录运行 Compose。数据位置和依赖以各服务 README 为准。可从 [Agent 使用指南](workspace/content/services/00-快速上手与一键启动.md) 查看网络和连接方式。
- 旧版实例可在 `~/.code-ark/services/` 或原来配置的运行目录使用 Compose 管理。
- 运行数据、凭据、日志及本地构建输出均不提交 Git。

## 结构变更规则

新增目录先确定归属，优先复用现有位置。目录移动必须说明路径、挂载和数据迁移影响，保留兼容或提供明确迁移方案。结构变更同时更新本文件、相关导航/README；涉及项目入口和结构时先同步 design，再同步其唯一 PRD 和 Plan。
