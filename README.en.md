# Code Ark

Docker Compose service templates for **AI agent infrastructure and personal self-hosting**. Start dependencies such as PostgreSQL, Redis, Milvus, and Temporal as needed, then connect through their native SDKs or APIs.

[Service catalog](./services/README.md) · [Quick start](#quick-start) · [Agent integration guide](./workspace/content/services/00-快速上手与一键启动.md) · [简体中文](./README.md)

[![CI](https://github.com/StephenQiu30/code-ark/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/StephenQiu30/code-ark/actions/workflows/ci.yml) [![MIT License](https://img.shields.io/badge/License-MIT-d78958?style=flat-square)](./LICENSE)

<p align="center">
  <img src="./assets/readme/hero.png" width="100%" alt="An ark carrying Docker Compose services you can start as needed">
</p>

## Quick start

Install Docker and Docker Compose v2. [Redis](./services/redis-start-local/README.md) runs without a `.env` file.

```bash
git clone https://github.com/StephenQiu30/code-ark.git
cd code-ark/services/redis-start-local
docker compose config --quiet
docker compose up -d --wait
docker compose exec redis redis-cli ping
```

A `PONG` response means your host application can connect to `127.0.0.1:6379`. Run `docker compose stop` to stop Redis. It stores data in the service directory’s `data/` folder.

## Service catalog

The repository provides **18 Compose configurations and one host-tool guide** covering databases, caches, vector search, messaging, workflows, object storage, and monitoring. The [service catalog](./services/README.md) lists default ports and dependencies. See the [migration notes](./services/README.md#从旧根目录布局迁移) for existing instances.

## Agents and self-hosting

- **Agent integration**. Start and verify each dependency using its README. An agent on the host uses the published port. An agent container on the same Docker network uses the service name and container port, such as `redis:6379`.
- **Self-hosting**. Follow the service README to configure credentials, storage, and upstream dependencies. Loopback bindings provide host-local access. Before making a service reachable from another host, configure authentication, network access controls, and backups for your deployment.

[Agent-readable index](./llms.txt) · [Knowledge base](./workspace/README.md)

## Daily use

Run Compose in the selected service directory. If the service requires a `.env` file, copy `.env.example` on first setup and fill in the required values. Follow its README for startup order and initialization.

```bash
docker compose ps -a
docker compose logs -f
docker compose stop
docker compose down
```

Ordinary `stop` and `down` preserve named volumes and bind mounts. Before running `down -v`, check which named volumes the project owns and back up their data.

## Contribute

[Request a service](https://github.com/StephenQiu30/code-ark/issues/new), contribute a template, or improve the docs. [Contribution guide](./CONTRIBUTING.md) · [Project structure](./PROJECT.md) · [Reuse guidelines](./SHARING.md) · [Security policy](./SECURITY.md)

## License

Original code, configuration, and documentation use the [MIT License](./LICENSE). Third-party software, images, and MediaCrawler follow their respective upstream licenses.
