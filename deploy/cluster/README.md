# Multi-Node Cluster Deployment Reference

本目录提供多节点横向扩容的最小参考配置，用于将新的 `agent-engine`（Rootless Podman）计算节点无缝接入中心集群。

## 前置条件

1. 中心控制面已部署（1 个或多个无状态 `backend` 副本 + 2 个主备 `event-hub` 副本 + 外部高可用 PostgreSQL 16）。
2. 所有 `backend` 与 `agent-engine` 节点已挂载同一份共享 POSIX 目录（如 NFSv4 / EFS / 阿里云 NAS）到宿主机的 `HARNESSRUN_SHARED_STORAGE_ROOT`（容器内固定挂载至 `/mnt/harnessrun`）。
3. 节点具备支持嵌套 Rootless Podman 的 Linux 内核（推荐 Ubuntu 22.04/24.04 或 Debian 12+，启用非特权 user namespace）。

## 扩容新增一台 Agent Engine 计算节点

在新 Linux 节点上准备 `.env.worker`：

```bash
HARNESSRUN_IMAGE_TAG=latest
HARNESSRUN_ENGINE_HOST_ID=engine-node-02
HARNESSRUN_ENGINE_CAPACITY=100
DATABASE_URL=postgres://harnessrun:<password>@<pg-host>:5432/harnessrun?sslmode=require
HARNESSRUN_BACKEND_URL=http://<internal-backend-lb>:8080
HARNESSRUN_ENGINE_TOKEN=<same-32+-byte-token-as-backend>
HARNESSRUN_SANDBOX_IMAGE=ghcr.io/unrealm-ai/harnessrun/sandbox:latest
HARNESSRUN_SHARED_STORAGE_ROOT=/mnt/shared/harnessrun
```

启动计算节点（自动向控制面注册并开始接收 Rootless Podman 沙箱任务）：

```bash
docker compose -f deploy/cluster/compose.worker-node.yaml --env-file .env.worker up -d
```

如需继续扩容，只需在更多机器上分配不同的 `HARNESSRUN_ENGINE_HOST_ID` 并执行同一条命令即可实现线性横向扩展。详细调度、存储与故障接管机制见 [`docs/scaling-and-cluster.md`](../../docs/scaling-and-cluster.md)。
