# Code Ark · Docker Compose Service Templates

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

Code Ark provides **18 Docker Compose service templates and one host-tool guide** for developers setting up infrastructure for agents and for people self-hosting their own services. Each service directory documents its prerequisites, settings, connection addresses, and verification commands.

[中文](./README.md) · [Quick start](#quick-start) · [Agents and self-hosting](#agents-and-self-hosting) · [Service catalog](./services/README.md) · [Contribute](#contribute)

## Quick start

With Docker Engine or Docker Desktop and Docker Compose v2 installed, try Redis:

```bash
git clone https://github.com/StephenQiu30/code-ark.git
cd code-ark/services/redis-start-local
docker compose config --quiet
docker compose up -d
docker compose exec redis redis-cli ping
```

A `PONG` response means your host application can connect to `127.0.0.1:6379`. Run `docker compose stop` when finished. Redis data is stored in the service directory's `data/` folder.

## Agents and self-hosting

- **Agent integration**. Choose a dependency from the catalog and follow its README to start and verify it. A host process uses the published port. An agent container on the same Docker network uses the service name and container port, such as `redis:6379`.
- **Self-hosting**. Follow each service guide for credentials and persistent storage. Default loopback bindings provide host-local access. For access from other hosts, configure access controls, authentication, and backups for your deployment.

[Compose integration guide](./workspace/content/services/00-快速上手与一键启动.md) · [Agent-readable index](./llms.txt) · [Knowledge base service](./workspace/README.md)

## Service catalog

Choose the databases, caches, messaging, workflows, vector search, storage, or monitoring services that your application needs. The complete list, default ports, and prerequisites are in the [service catalog](./services/README.md). Before upgrading a clone that uses the old directory layout, read the [migration notes](./services/README.md#从旧根目录布局迁移).

## Daily use

Run these commands inside the selected service directory:

```bash
docker compose ps -a
docker compose logs -f
docker compose stop
docker compose up -d
docker compose down
```

Some services require an existing database or initialization scripts. Follow the service README for startup order. When a service needs a `.env` file, copy `.env.example` on the first run and fill in your own credentials. Ordinary `stop` and `down` preserve volumes and bind mounts. Before using `down -v`, check which named volumes the project owns and back up their data.

## Contribute

Missing a service you use? [Request it](https://github.com/StephenQiu30/code-ark/issues/new) or add a template using the [contribution guide](./CONTRIBUTING.md). Startup fixes, documentation corrections, and practical feedback are welcome. Automation conventions live in [AGENTS.md](./AGENTS.md).

New commits and PR titles use `type(scope): description`, with a required scope, for example `docs(project): define repository structure`. See [PROJECT.md](./PROJECT.md) for directory responsibilities, [SHARING.md](./SHARING.md) for reuse and third-party licensing, [SECURITY.md](./SECURITY.md) for security reporting, and the [code of conduct](./CODE_OF_CONDUCT.md).

**If Code Ark saves you setup time, [give it a Star](https://github.com/StephenQiu30/code-ark).**

## License

Original repository code, configurations, and documentation use the [MIT License](./LICENSE). Third-party software, images, and MediaCrawler remain subject to their own upstream licenses.
