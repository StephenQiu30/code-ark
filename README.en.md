# Code Ark · Local Docker Development Toolbox

<p align="center">
  <img src="./assets/readme/hero.png" width="100%" alt="Code Ark: choose local infrastructure and start it with Docker Compose. A conceptual ark carries modular service containers.">
</p>

<p align="center">
  <a href="https://github.com/StephenQiu30/code-ark/stargazers"><img src="https://img.shields.io/github/stars/StephenQiu30/code-ark?style=flat-square&amp;color=407898" alt="GitHub Stars"></a>
  <a href="https://github.com/StephenQiu30/code-ark/commits/main"><img src="https://img.shields.io/github/last-commit/StephenQiu30/code-ark?style=flat-square&amp;color=407898" alt="Last commit"></a>
  <a href="https://docs.docker.com/compose/"><img src="https://img.shields.io/badge/Docker-Compose-407898?style=flat-square&amp;logo=docker&amp;logoColor=white" alt="Docker Compose"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-d78958?style=flat-square" alt="MIT License"></a>
</p>

**Spend your setup time building your application.**

Code Ark (代码方舟) is an out-of-the-box local Docker development environment toolbox. The repository currently provides **17 independently usable Docker Compose configurations, one host-tool guide**, and the [`workspace/`](./workspace/README.md) Next.js + Fumadocs knowledge base. A redesigned **Go single-binary CLI + embedded Web console** is currently being architected.

[中文](./README.md) · [Get Code Ark](#get-code-ark) · [Quick start](#quick-start) · [Service catalog](#service-catalog) · [FAQ](./workspace/content/faq.md#english-faq) · [Contribute](#contribute)

## Get Code Ark

Latest: [v0.1.0-alpha.1 historical notes](./workspace/content/releases/v0.1.0-alpha.1.md).

| Option | Entry point | Current scope |
| --- | --- | --- |
| One-click toolbox (Go + Web) | [Quick start](#quick-start) below & [Quickstart Guide](./workspace/content/services/00-快速上手与一键启动.md) | Single-binary CLI + embedded Web console, `.env` generation, and native probes |
| Docker Compose | [Manual Compose](#manual-compose) below & [service index](./services/README.md) | Follow each service guide directly |
| Knowledge base | [workspace/README.md](./workspace/README.md) | Serves `workspace/content/` via Next.js + Fumadocs |

> The earlier Tauri 2 desktop prototype has been removed in favor of the Go single-binary CLI + Web console architecture. See the [FAQ and project facts](./workspace/content/faq.md#english-faq), [desktop and dependency preset evidence](./workspace/content/research/08-桌面全局消息与预设启动验证.md), and [remaining preset evidence](./workspace/content/research/09-其余预设真实启动验证.md) for historical baseline findings.

## Toolbox capabilities

- **Single-binary CLI + embedded Web console:** launch with one command (`127.0.0.1:1231`) without desktop code-signing/notarization overhead.
- **Preflight & dependency orchestration:** check Docker, Compose v2, and ports, order dependencies, auto-generate `.env` credentials, and preserve existing `.env` files.
- **Lightweight native probes & connection snippets:** verify real readiness via Go TCP/HTTP/Redis probes, stream logs, and copy ready-to-use endpoints.
- **Non-destructive isolation:** keep runtime data in `~/.code-ark/services/` outside the repository and never overwrite existing `.env` files.

See the [Quickstart & Service Guides](./workspace/content/services/00-快速上手与一键启动.md) and the [knowledge base index](./workspace/content/index.mdx) for per-service configuration, credentials, and architecture documents.

## Quick start

### Option 1: One-click toolbox (recommended)

Requires **Docker Engine / Docker Desktop (Compose v2+)** and **Go 1.24+**:

```bash
git clone https://github.com/StephenQiu30/code-ark.git
cd code-ark
go build -o bin/codeark ./cmd/codeark

# 1) Start the embedded Web console (http://127.0.0.1:1231)
./bin/codeark serve

# 2) Or use the CLI directly for presets or individual services
./bin/codeark preflight
./bin/codeark up backend-mysql
./bin/codeark up redis
./bin/codeark status
./bin/codeark stop backend-mysql
```

### Manual Compose

Start with Redis directly using `docker compose`:

```bash
cd services/redis-start-local
docker compose up -d
docker compose exec redis redis-cli ping
```

A `PONG` response means your host application can connect to `127.0.0.1:6379`. Run `docker compose stop` when finished; AOF data is kept in the service's `data/` directory.

> Some services need `.env`, initialization SQL, or an existing database. Check each service's README or its dedicated page under [Quickstart & Service Guides](./workspace/content/services/00-快速上手与一键启动.md) first.

## Service catalog

The complete list of services, default ports, and prerequisites lives in [services/README.md](./services/README.md). Choose only what you need from the databases, caches, messaging, workflows, search, storage, and monitoring projects.

```text
services/    # 17 Compose projects and one host-tool guide
```

Before updating an existing clone, read the [migration notes](./services/README.md#从旧根目录布局迁移) and preserve your local configuration and data.

## Daily use

Run these commands inside the selected service directory:

```bash
docker compose ps -a           # Include one-shot initialization tasks
docker compose logs -f        # Follow logs
docker compose stop           # Stop containers
docker compose up -d          # Start again
docker compose down           # Remove this project's containers and networks
```

For services that need `.env`, copy `.env.example` **on the first run** and set your own values. Keep an existing `.env`; PowerShell users can use `Copy-Item .env.example .env`. Never commit passwords, tokens, or API keys.

<details>
<summary><strong>Will my data persist? How do application containers connect?</strong></summary>

- `stop` and ordinary `down` preserve persistent directories and named volumes. `down -v` deletes this project's named volumes, not host bind mounts or external databases.
- Host applications use published ports. Inside a container, `localhost` means that container; follow its service guide for service names, container ports, or host access.
- Start `pgsql-start-local` before Temporal. Canal reuses MySQL and requires ROW binlogging plus a replication account. Seata and XXL-Job need accessible MySQL databases and their metadata tables.
- Nacos uses the explicitly named volume `nacos-start-local-data`, created by Compose without `external: true`. `down -v` requests its removal; verify ownership and data before cleanup. See its guide.
- Start Elastic Stack with `./start.sh`. Its precheck requires at least 6 GB of Docker VM memory; use WSL or a compatible shell on Windows.

</details>

These configurations target local development and learning. Production deployment needs environment-specific authentication, TLS, backups, availability, and capacity planning. Consult each service’s Compose file and guide for image versions, ports, and dependencies.

## Contribute

Missing a service you use? [Request it](https://github.com/StephenQiu30/code-ark/issues/new) or add a template using the [contribution guide](./CONTRIBUTING.md). Startup fixes, documentation corrections, and practical feedback are welcome. Automation conventions live in [AGENTS.md](./AGENTS.md).

New commits and PR titles use `type(scope): description`, with a required scope, for example `docs(project): define repository structure`. See [PROJECT.md](./PROJECT.md) for directory responsibilities, [SHARING.md](./SHARING.md) for reuse and third-party licensing, [SECURITY.md](./SECURITY.md) for security reporting, and the [code of conduct](./CODE_OF_CONDUCT.md).

**If Code Ark saves you setup time, [give it a Star](https://github.com/StephenQiu30/code-ark).** Keep this toolbox handy for your next project.

## License

Original repository code, configurations, and documentation use the [MIT License](./LICENSE). Third-party software, images, and MediaCrawler remain subject to their own upstream licenses.
