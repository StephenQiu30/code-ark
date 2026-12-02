# 常见问题 · FAQ

## 代码方舟适合什么场景？

代码方舟提供 18 套 Docker Compose 服务配置和 1 份宿主机工具指南，适合开发者搭建 Agent 依赖、本地联调和个人自建服务。每个服务目录记录启动依赖、配置、连接方式和持久化位置。[完整服务索引](https://github.com/StephenQiu30/code-ark/blob/main/services/README.md)

## 怎样启动和验证？

安装 Docker 与 Compose v2，进入目标服务目录，先完成该服务 README 中的配置和依赖，再执行 `docker compose up -d`。查看 `docker compose ps -a`，并用服务文档列出的客户端或 API 验证连接。[Compose 接入指南](services/00-快速上手与一键启动.md)

## Agent 应该使用哪个地址？

宿主机 Agent 使用发布端口。同一 Docker 网络中的 Agent 容器使用服务名和容器端口，例如 `redis:6379`。独立的 Compose 项目可以引用该服务所在的 Docker 网络。[容器网络示例](services/00-快速上手与一键启动.md#从-agent-连接)

## 怎样管理已有实例？

在启动服务时使用的 Compose 目录执行 `docker compose stop` 或 `docker compose down`，保留持久化数据。旧版 Code Ark 启动的实例也可在原运行目录使用 Compose 管理。[已有 CLI 运行目录](services/00-快速上手与一键启动.md#已有-cli-运行目录)

<a id="english-faq"></a>

## English FAQ

**What is Code Ark?** It provides Docker Compose templates for agents' dependencies, software development, and personal self-hosting. Find a service in the catalog, then use its README for credentials, dependencies, and the connection check. [Service catalog](https://github.com/StephenQiu30/code-ark/blob/main/services/README.md)

**How do agents connect?** A host process uses the published address. An agent container shares the service's Docker network and uses its service name and container port.

**Will stopping a service delete its data?** Ordinary `stop` and `down` preserve named volumes and bind mounts. Check each service's bind mounts or volume before moving a deployment or removing a volume.
