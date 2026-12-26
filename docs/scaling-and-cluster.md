# 从单机到无限横向扩容：集群架构与部署指南

HarnessRun 的架构天然面向 **Local Dev -> Single-Server Secure -> Infinite Multi-Node Cluster** 三级平滑演进，所有层级共享同一套协议、状态机与故障恢复机制。

---

## 1. 三级部署拓扑对比

| 阶段 | 沙箱模式 | 拓扑组成 | 适用场景 |
| --- | --- | --- | --- |
| **1. 本地开发（Local Dev）** | `HARNESSRUN_SANDBOX_MODE=process` | 单机 `./start.sh`（或宿主机 `tools/runtime.py` 零 Docker 启动） | 本机快速体验、二次开发、Prompt 与工具调试 |
| **2. 单服务器生产（Single-Server）** | `HARNESSRUN_SANDBOX_MODE=podman` | 单台 Linux 服务器 `./start.sh --host` + Rootless Podman 容器隔离 | 中小团队私有化、个人独立 SaaS 首发 |
| **3. 大规模集群（Multi-Node Cluster）** | `HARNESSRUN_SANDBOX_MODE=podman` | `N` × 无状态 `backend` + `2` × 主备 `event-hub` + `M` × `agent-engine` 计算节点 + HA PostgreSQL + S3 + 共享工作盘（NFS/EFS/CFS） | 企业级大规模并发、多租户 SaaS 商业集群 |

---

## 2. 横向扩容架构与关键机制

```mermaid
flowchart TB
    lb["L7 Load Balancer / Ingress (HTTPS + SSE)"]
    subgraph cp["Stateless Control Plane (N Replicas)"]
        b1["backend-1"]
        b2["backend-2"]
        bN["backend-N"]
    end
    subgraph hub["Coordinator HA (Active / Standby)"]
        h1["event-hub-1 (PG Advisory Lock Leader)"]
        h2["event-hub-2 (Hot Standby)"]
    end
    subgraph compute["Horizontally Scalable Compute Nodes (M Nodes)"]
        e1["agent-engine-node-1\n(Rootless Podman Sandboxes)"]
        e2["agent-engine-node-2\n(Rootless Podman Sandboxes)"]
        eM["agent-engine-node-M\n(Rootless Podman Sandboxes)"]
    end
    pg[("HA PostgreSQL 16\n(State / Scheduling Locks / Event Log)")]
    s3[("Object Storage (S3 / MinIO)\n(Skills / Delivered Artifacts)")]
    nfs[("Shared POSIX Storage (NFS / EFS)\n(/mnt/harnessrun Workspaces & Native History)")]

    lb --> b1 & b2 & bN
    b1 & b2 & bN --> pg
    b1 & b2 & bN --> s3
    b1 & b2 & bN --> nfs
    h1 & h2 --> pg
    h1 --> lb
    e1 & e2 & eM <-->|"注册 / 心跳 / 代次分配"| b1
    e1 & e2 & eM --> pg
    e1 & e2 & eM --> nfs
```

### 2.1 无状态控制面（`backend` 水平扩容）
- 任意增加 `backend` 副本数，前端静态资源与 `/api/v1`、SSE 流由负载均衡统一分发。
- 多副本并发提交 Input、分配 Session 与回收环境全部由 PostgreSQL 短事务、唯一约束和行锁裁决，杜绝重复受理与双分配。
- SSE 断线重连到任意其他 `backend` 副本时，通过 `Last-Event-ID` / `resume_cursor` 从同一张事件表无缝续读。

### 2.2 高可用协调面（`event-hub` Active-Standby）
- 建议部署 **2 个及以上** `event-hub` 实例。
- 实例通过 PostgreSQL 会话级排他锁（`pg_try_advisory_lock(0x4852554e, 1)`）选举全局唯一 Leader，负责自动数据库迁移、Cron 定时触发、任务回报补偿与 IM 机器人长连接；Leader 宕机或失锁后 Standby 在数秒内自动接管。

### 2.3 计算面无限横向扩容（`agent-engine` + Rootless Podman）
- 每个 `agent-engine` 节点启动时使用唯一稳定的 `HARNESSRUN_ENGINE_HOST_ID` 向 `backend` 注册自身地址、运行模式（`podman`）与最大并发容量（`HARNESSRUN_ENGINE_CAPACITY`，默认 `100`）。
- 扩容只需在新宿主机启动新的 `agent-engine` 容器并指向同一套 `DATABASE_URL`、`HARNESSRUN_BACKEND_URL`、`HARNESSRUN_ENGINE_TOKEN` 与共享挂载目录 `/mnt/harnessrun`，无需重启控制面，秒级加入调度池。
- 参考配置见 [`deploy/cluster/compose.worker-node.yaml`](../deploy/cluster/compose.worker-node.yaml) 与 [`deploy/cluster/README.md`](../deploy/cluster/README.md)。

---

## 3. 故障接管与会话恢复保障

1. **Engine 节点宕机 / 失联接管**：
   - `podman` 模式下，当某个 Engine 节点连续 **15 秒** 未上报心跳，`backend` 自动撤销该节点管理的全部容器代次（`instance_generation`）并释放容量。
   - 待处理队列立即重新调度至其他健康 Engine 节点，新节点基于递增后的 `instance_generation` 拉起全新 Rootless Podman 容器，自动挂载共享存储上的原工作目录、SQLite 命令账本与 Harness 原生会话历史继续运行。
2. **单个沙箱容器异常退出**：
   - 在线 Engine 探测到某个环境容器被 OOM Kill 或异常移除时，立即上报失联；控制面撤销旧代次，在健康节点上无缝重建容器，被中断的旧 Turn 明确标记为中断，不盲目重放未知副作用。
3. **旧代次防脑裂（Generation Fencing）**：
   - 即使网络分区恢复后旧容器重新联网，其持有的旧 `instance_generation` 与配置凭据已被服务端撤销，旧容器的 `sandbox-runner` 无法再领取配置或写入事件，会自动安全退出。

---

## 4. 安全隔离边界提醒（生产必读）

- **必须启用 `HARNESSRUN_SANDBOX_MODE=podman`**：Rootless Podman 为每个 Environment 施加非 root 用户、只读根文件系统、禁用 Capabilities 与提权、`--memory=2g`、`--pids-limit=256`、`--ulimit=nproc=256:256`、`--tmpfs=/tmp:rw,nosuid,nodev,size=512m` 与独立命名空间隔离。
- **公网反代必须封禁内部路径**：仅暴露公网域名到 `backend`，并显式拦截 `/api/internal/v1/` 与内部 `/mcp/*` 路径（详见 [SECURITY.md](../SECURITY.md) 与 [部署指南](deployment.md)）。
- **共享存储权限与锁**：多 Engine 节点须挂载同一份支持 POSIX 文件锁的共享工作目录（如 NFSv4 / AWS EFS / 阿里云 NAS）到 `/mnt/harnessrun`，并将静态资产/交付文件配置到 S3 兼容对象存储（`HARNESSRUN_STORAGE_S3_*`）。
