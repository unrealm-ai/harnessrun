<h1 align="center">
  <a href="https://github.com/unrealm-ai/harnessrun"><img src="web/public/brand/mark.svg" alt="HarnessRun" height="40" valign="middle" /></a>&nbsp; HarnessRun
</h1>

<p align="center">
  An open-source, enterprise-grade Agent runtime foundation — <b>fork this repo and customize only the frontend to ship your own self-hosted enterprise Agent platform or vertical Agent app</b>. Native Rootless Podman isolation, pluggable harnesses, horizontal scaling, failover recovery, and a complete multi-tenant backend out of the box.
</p>

<p align="center">
  <a href="https://github.com/unrealm-ai/harnessrun/stargazers"><img src="https://img.shields.io/github/stars/unrealm-ai/harnessrun?style=flat&amp;label=%E2%98%85&amp;color=159F73" alt="GitHub Stars" /></a>
  <a href="https://github.com/unrealm-ai/harnessrun/actions/workflows/images.yml"><img src="https://img.shields.io/github/actions/workflow/status/unrealm-ai/harnessrun/images.yml?style=flat&amp;label=images&amp;logo=githubactions&amp;logoColor=white" alt="Container Images CI" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache_2.0-159F73?style=flat" alt="License: Apache 2.0" /></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&amp;logo=go&amp;logoColor=white" alt="Go 1.26+" /></a>
  <a href="web/package.json"><img src="https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat&amp;logo=vuedotjs&amp;logoColor=white" alt="Vue 3.5" /></a>
  <img src="https://img.shields.io/badge/macOS%20%7C%20Linux%20%7C%20Docker%20%7C%20Podman-24292F?style=flat" alt="Supported platforms: macOS, Linux, Docker, Podman" />
</p>

<p align="center">
  <b>English</b> ·
  <a href="docs/zh-CN/README.md">简体中文</a> ·
  <a href="docs/ja-JP/README.md">日本語</a> ·
  <a href="docs/ar-SA/README.md">العربية</a>
</p>

<p align="center">
  <a href="#fork-to-ship">Fork to Ship</a> ·
  <a href="#quick-start">Quick Start</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="docs/forking-guide.md">Fork &amp; Customize</a> ·
  <a href="docs/scaling-and-cluster.md">Cluster Scaling</a> ·
  <a href="docs/deployment.md">Deployment</a> ·
  <a href="https://github.com/unrealm-ai/harnessrun/issues">Issues</a>
</p>

<p align="center">
  <img src="docs/assets/readme/preview-carousel-en.webp" alt="HarnessRun preview: unified Agent console, sandbox workbench, long-running task approvals, Agent Hub, enterprise MCP plugins, per-surface permissions, and multi-IM channels" width="100%" />
</p>


## Why HarnessRun

| Capability | Overview | Docs |
| --- | --- | --- |
| **Rootless Podman &amp; Dual Runtime Modes** | Switch seamlessly between lightweight local `process` mode (macOS/Linux dev) and Rootless `podman` containers (filesystem, process, network, and cgroup resource isolation) | [Execution Modes](sandbox-runner/docs/execution-modes.md) · [SECURITY.md](SECURITY.md) |
| **Infinite Horizontal Scaling** | Stateless multi-replica Backend control plane, PostgreSQL advisory-lock HA Event Hub, and horizontally scalable Agent Engine compute nodes with generation-fenced scheduling | [Cluster Scaling](docs/scaling-and-cluster.md) · [Engine Dispatch](backend/docs/engine-dispatch.md) |
| **Built-in Failover &amp; Session Recovery** | Automatic 15s heartbeat loss detection, container crash recovery, cross-node takeover, cursor-resumable SSE streams, and native harness history continuity | [Runtime &amp; Isolation](docs/architecture/runtime-and-isolation.md) · [Lifecycle](docs/architecture/conversation-lifecycle.md) |
| **Multiple Built-in Harnesses** | Native RPC integration for Pi, Codex, and Claude Code harnesses — keeping model keys, DB credentials, and control APIs strictly outside the sandbox | [Built-in Harnesses](agent-engine/docs/builtin-claude-code.md) · [Session Runtime](agent-engine/docs/session-runtime.md) |
| **Full Enterprise Capabilities Out of the Box** | Includes Feishu (Lark), DingTalk, WeCom channels, Model Proxy &amp; Credits, Image/Video generation, Xiaohongshu runtime, Agent templates, Skills, MCP, and Human-in-the-Loop approvals | [Collaboration Guide](docs/guides/channels-and-collaboration.md) · [Capabilities Guide](docs/guides/employees-and-capabilities.md) |
| **Fork-Ready Under Apache-2.0** | Clean separation between runtime infrastructure and frontend UI — fork, rebrand or replace the frontend, and ship your own private enterprise Agent platform or vertical Agent app with zero commercial restrictions | [Forking Guide](docs/forking-guide.md) · [LICENSE](LICENSE) |


## Fork to Ship

HarnessRun handles the hard Agent infrastructure and enterprise backend for you. **Fork this repository and customize only the frontend** to deliver either a self-hosted enterprise Agent platform or a dedicated vertical Agent application:

| Layer | What You Reuse vs. Customize | Where to Start |
| --- | --- | --- |
| **Reuse Out of the Box (Backend &amp; Runtime)** | Rootless Podman / Process dual-mode sandbox, pluggable harnesses (Pi / Codex / Claude Code), stateless horizontal scaling, failover &amp; session recovery, multi-tenant workspaces, approvals, model proxy, and Feishu / DingTalk / WeCom channels | [`agent-engine/`](agent-engine/README.md) · [`backend/`](backend/README.md) · [`event-hub/`](event-hub/README.md) |
| **Path A: Enterprise Self-Hosted Agent Platform** | Fork and swap brand assets, copy, and navigation in the bundled Vue 3 workbench — deploy privately on a single server or multi-node intranet cluster for your organization or enterprise clients | [`web/public/brand/`](web/public/brand/) · [`web/src/direction2/`](web/src/direction2/) |
| **Path B: Vertical Agent App / Commercial SaaS** | Keep the entire backend and sandbox engine untouched; connect your own React / Next.js / Vue / mobile frontend via standard REST + SSE APIs and mount static assets with `HARNESSRUN_WEB_DIR` | [OpenAPI Contract](backend/contracts/openapi.yaml) · [Forking Guide](docs/forking-guide.md) |


## Quick Start

### Option 1: Local Development (macOS / Linux, Process Mode)

```bash
git clone https://github.com/unrealm-ai/harnessrun.git
cd harnessrun
./start.sh
```

### Option 2: Single-Server Production (Rootless Podman Isolation)

```bash
./start.sh --host
```

### Option 3: Multi-Node Horizontal Cluster

Scale stateless `backend` replicas and `agent-engine` worker nodes across multiple hosts backed by shared PostgreSQL and S3/NFS storage. See [Cluster Scaling Guide](docs/scaling-and-cluster.md) and [`deploy/cluster/`](deploy/cluster/README.md).

<details>
<summary>Common <code>./start.sh</code> commands, deployment details, and GHCR images</summary>

| Command | Description |
| --- | --- |
| `./start.sh` / `./start.sh up` | Pull and start the latest verified release |
| `./start.sh --version v1.2.3` | Pin a specific release tag or full Git SHA |
| `./start.sh --host` | Start in server mode (manual admin signup, Rootless Podman sandbox) |
| `./start.sh up --build` | Build images locally from source for development |
| `./start.sh status` | Show container status and health checks |
| `./start.sh logs` | Show exit codes, OOM state, restart counts, error categories, and service logs |
| `./start.sh down` | Stop containers (keeps database volume and `~/.harnessrun` data directory) |

**Multi-arch GHCR images (`linux/amd64` + `linux/arm64`):**

| Image | Contents |
| --- | --- |
| `ghcr.io/unrealm-ai/harnessrun/backend` | Stateless Backend control plane and bundled Web console static assets |
| `ghcr.io/unrealm-ai/harnessrun/event-hub` | HA Event Hub service, embedded PostgreSQL migrations, schedulers, and IM connectors |
| `ghcr.io/unrealm-ai/harnessrun/agent-engine` | Agent Engine, Pi / Codex / Claude Code runtimes, managed `harnessrun` CLI, rootless Podman, and Sandbox Runner |
| `ghcr.io/unrealm-ai/harnessrun/sandbox` | Standalone Sandbox Runner and builtin-mcp image for Rootless Podman mode |
| `ghcr.io/unrealm-ai/harnessrun/xhs-runtime` | Optional Xiaohongshu runtime image (started on demand) |

Release tagging details: [docs/spec/tagged-multiarch-release.md](docs/spec/tagged-multiarch-release.md).

</details>

---

## Architecture
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/architecture/assets/architecture-dark.png" />
    <img src="docs/architecture/assets/architecture-en.png" alt="HarnessRun system architecture diagram: horizontally scalable peer Agent Engine instances with 1-to-1 isolated swappable Harness and Code Sandbox pairs" width="100%" />
  </picture>
</p>

> More design docs: [Architecture Overview](docs/architecture/README.md) · [Domain Model](docs/architecture/domain-model.md) · [Conversation Lifecycle](docs/architecture/conversation-lifecycle.md) · [Forking &amp; Customization Guide](docs/forking-guide.md) · [Repo Docs Index](docs/README.md)

---

## Community &amp; Contributing

- **Repository &amp; Docs**: [GitHub](https://github.com/unrealm-ai/harnessrun) · [Forking Guide](docs/forking-guide.md) · [Cluster Scaling](docs/scaling-and-cluster.md) · [Deployment Guide](docs/deployment.md) · [Contributing Guide](CONTRIBUTING.md)
- **Feedback &amp; Issues**: Report bugs, request features, or share what you built on HarnessRun in **[GitHub Issues](https://github.com/unrealm-ai/harnessrun/issues)**.
- **Security**: Please review [SECURITY.md](SECURITY.md) before public or multi-tenant deployment.

<a href="https://github.com/unrealm-ai/harnessrun/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=unrealm-ai/harnessrun" alt="HarnessRun Contributors" />
</a>

<p align="center">
  <a href="https://star-history.com/#unrealm-ai/harnessrun&Date">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=unrealm-ai/harnessrun&type=Date&theme=dark" />
      <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=unrealm-ai/harnessrun&type=Date" />
      <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=unrealm-ai/harnessrun&type=Date" width="840" />
    </picture>
  </a>
</p>

## License

Released under the standard **[Apache License 2.0](LICENSE)**. You are free to fork, modify, self-host, white-label, and build commercial or SaaS services on top of HarnessRun. See [NOTICE](NOTICE) for third-party attributions.
