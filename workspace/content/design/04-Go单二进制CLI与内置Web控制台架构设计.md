# 04 Go 单二进制 CLI 与内置 Web 控制台架构设计

> 历史设计。当前方向见 [05 服务模板与接入设计](05-服务模板与接入设计.md)。原确认来源为 [`C10`–`C12`](../requirement/01-工作箱产品总览与核心诉求.md#7-架构重构与目录调整增量确认2026-11-29)。

## 1. 架构目标

将 Code Ark 工具箱从重型桌面客户端收敛为 **Go 单二进制 CLI + 内置 `embed` React Web 控制台**：

- **零额外运行时依赖**：用户只需本机已安装 Docker 与 Compose v2，下载单个 `codeark` 可执行文件即可运行 `codeark serve`（或直接运行 `codeark up <service|scene>`）。
- **零外部 Go 依赖**：`cmd/` 与 `internal/` 优先基于 Go 标准库实现（`net/http`、`net`、`os/exec`、`embed`、`crypto/rand`），构建快速、跨平台静态编译无 CGO 依赖。
- **非破坏性数据隔离**：运行时配置与生成的 `.env` 默认写入 `~/.code-ark/services/<service>/`（可通过 `CODEARK_HOME` 覆盖），不修改仓库 `services/` 源码，不覆盖用户已有 `.env`。

## 2. 目录结构

```text
embed.go          # 白名单内嵌 services/ 模板（排除 .env 与运行数据目录）
cmd/codeark/
├── main.go       # CLI 子命令（serve/list/preflight/up/stop/down/status/logs）
└── dist/         # web/ 构建产物（由 //go:embed all:dist 打入二进制）
internal/
├── catalog/      # 服务元数据、场景预设与依赖拓扑排序
├── preflight/    # Docker / Compose v2 版本检测与宿主机端口占用检查
├── probe/        # Go 原生轻量探针（TCP / HTTP / Redis RESP PING）
├── runtime/      # 工作区目录初始化、非破坏性 .env 生成与 docker compose 调用
└── server/       # 本地 HTTP API 与内置 Web 控制台静态资源服务
web/              # React + TypeScript + Vite + Tailwind CSS 控制台源码
```

Go 代码遵循 **Google Go Style Guide**，提交前需通过 `gofmt`、`go vet ./...` 与 `go test -race ./...`。

## 3. 核心流程

1. **预检（`internal/preflight`）**：检测 `docker info`、`docker compose version` 以及目标服务默认宿主机端口（`127.0.0.1:<port>`）是否被占用。
2. **依赖拓扑与配置准备（`internal/catalog` + `internal/runtime`）**：按依赖顺序（如 `temporal -> pgsql`、`canal/seata/xxjob -> mysql`）展开目标服务，复制 `services/<dir>/` 模板到工作区，若目标目录尚无 `.env` 则按规则生成安全随机凭据。
3. **编排与原生探针（`internal/runtime` + `internal/probe`）**：调用 `docker compose up -d` 启动，随后通过 Go 原生 TCP / HTTP / Redis `PING` 探针确认服务真正可连接。
4. **CLI 与 Web 控制台双入口（`cmd/codeark` + `internal/server`）**：CLI 适合脚本与终端用户；`codeark serve` 默认监听 `127.0.0.1:1231`，提供可视化场景/服务管理、日志查看与连接片段复制。

[返回设计导航](00-设计导航.md)
