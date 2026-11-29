# Code Ark 知识库服务

用 Next.js 和 Fumadocs 发布 `content/` 中的 Code Ark 文档。支持目录导航、全文搜索、页面 Markdown、全文索引（`/llms.txt`、`/llms-full.txt`）、页面预览图（OG）和 Mermaid 图表。

English Summary: Next.js + Fumadocs knowledge-base viewer for `workspace/content/`. Supports sidebar navigation, full-text search, `.md` endpoints, `/llms.txt`, `/llms-full.txt`, Open Graph images, and Mermaid diagrams.

## 本机运行

在 `workspace/` 目录通过 Docker Compose 启动：

```sh
cd workspace
docker compose up -d --build --wait
```

[知识库首页](http://127.0.0.1:1230/docs) 默认仅在本机 `127.0.0.1:1230` 开放。需要更换端口时，可在命令前设置 `WORKSPACE_PORT`。对外使用其他阅读地址时，构建前设置 `WORKSPACE_PUBLIC_URL`，页面分享预览图将使用该地址。更新正文后用同一条命令重新构建。

## 开发与验证

在 `workspace/` 使用 Node.js 24 和项目锁定的 pnpm 版本（`pnpm@12.4.2`）：

```sh
cd workspace
pnpm install --frozen-lockfile
pnpm dev
```

开发服务器默认使用 `3000` 端口。运行 `pnpm lint`、`pnpm types:check`、`pnpm format:check` 和 `pnpm build` 检查工程。对运行中的服务执行 `pnpm exec playwright install chromium` 和 `pnpm test:e2e`。端到端测试默认访问 `1230` 端口，其他地址可通过 `WORKSPACE_BASE_URL` 指定。

## 内容与阅读入口

- [知识库索引](content/index.mdx) 和 [`content/meta.json`](content/meta.json) 维护导航，正文按 `requirement/`、`design/`、`prd/`、`plan/`、`research/`、`releases/`、`templates/` 组织在 `content/` 下。
- `/docs` 提供网页阅读，`/api/search` 提供搜索，同一文档 URL 加 `.md` 可读 Markdown。`/llms.txt` 和 `/llms-full.txt` 分别提供索引和全文。

[返回项目首页](../README.md) · [文档中心](../docs/00-文档导航.md)
