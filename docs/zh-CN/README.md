<h1 align="center">
  <a href="https://github.com/unrealm-ai/harnessrun"><img src="../../web/public/brand/mark.svg" alt="HarnessRun" height="40" valign="middle" /></a>&nbsp; HarnessRun
</h1>

<p align="center">
  面向开发者的企业级开源 Agent 运行底座——<b>直接 Fork，只改前端，即可交付你自己的企业级私有化部署 Agent 平台或垂直 Agent 应用</b>。原生集成 Rootless Podman 沙箱隔离、多 Harness 编排、多节点横向扩容、故障接管、会话恢复与完整多租户/IM 后端，单机即跑，无需从零造轮子。
</p>

<p align="center">
  <a href="https://github.com/unrealm-ai/harnessrun/stargazers"><img src="https://img.shields.io/github/stars/unrealm-ai/harnessrun?style=flat&amp;label=%E2%98%85&amp;color=159F73" alt="GitHub Stars" /></a>
  <a href="https://github.com/unrealm-ai/harnessrun/actions/workflows/images.yml"><img src="https://img.shields.io/github/actions/workflow/status/unrealm-ai/harnessrun/images.yml?style=flat&amp;label=images&amp;logo=githubactions&amp;logoColor=white" alt="Container Images CI" /></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache_2.0-159F73?style=flat" alt="License: Apache 2.0" /></a>
  <a href="../../backend/go.mod"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&amp;logo=go&amp;logoColor=white" alt="Go 1.26+" /></a>
  <a href="../../web/package.json"><img src="https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat&amp;logo=vuedotjs&amp;logoColor=white" alt="Vue 3.5" /></a>
  <img src="https://img.shields.io/badge/macOS%20%7C%20Linux%20%7C%20Docker%20%7C%20Podman-24292F?style=flat" alt="Supported platforms: macOS, Linux, Docker, Podman" />
</p>

<p align="center">
  <a href="../../README.md">English</a> ·
  <b>简体中文</b> ·
  <a href="../ja-JP/README.md">日本語</a> ·
  <a href="../ar-SA/README.md">العربية</a>
</p>

<p align="center">
  <a href="#fork-即用">Fork 即用</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#系统架构">系统架构</a> ·
  <a href="../forking-guide.md">Fork 与二次开发</a> ·
  <a href="../scaling-and-cluster.md">集群横向扩容</a> ·
  <a href="../deployment.md">部署指南</a> ·
  <a href="https://github.com/unrealm-ai/harnessrun/issues">Issues</a>
</p>

<p align="center">
  <img src="../assets/readme/preview-carousel-zh.webp" alt="HarnessRun 界面预览：Agent 统一工作台、沙箱执行控制台、长周期任务人工审批、Agent 广场、企业 MCP 插件生态、分场景权限能力包与多端企业 IM 接入" width="100%" />
</p>


## 核心架构优势

| 能力 | 说明 | 相关文档 |
| --- | --- | --- |
| **Rootless Podman 隔离与双运行模式** | 原生支持轻量级本机进程（`process`）与 Rootless Podman 容器沙箱（`podman`）双模式，按需创建独立沙箱，实现文件系统、进程、网络及资源限额隔离 | [执行模式](../../sandbox-runner/docs/execution-modes.md) · [SECURITY.md](../../SECURITY.md) |
| **单机即跑，多节点无限横向扩容** | 无状态多副本 Backend 控制面、PostgreSQL Advisory Lock 单活主备 Event Hub、可无限横向扩展的 Agent Engine 计算节点与代次调度 | [集群横向扩容](../scaling-and-cluster.md) · [Engine 调度](../../backend/docs/engine-dispatch.md) |
| **内置任务调度、故障接管与会话恢复** | 心跳失联 15 秒自动释放代次并跨节点接管重建沙箱，原生 Harness 历史连续恢复，可靠事件游标支持 SSE 断线续读 | [运行时与隔离](../architecture/runtime-and-isolation.md) · [会话生命周期](../architecture/conversation-lifecycle.md) |
| **原生多 Harness 托管与凭据隔离** | 原生 RPC 集成 Pi、Codex、Claude Code 等引擎；模型密钥、数据库凭据与控制面留在 Engine 侧，绝不暴露进沙箱容器 | [内置引擎](../../agent-engine/docs/builtin-claude-code.md) · [Session 运行时](../../agent-engine/docs/session-runtime.md) |
| **开箱即用的完整企业级业务能力** | 内置飞书/钉钉/企微长连接渠道、官方模型代理与积分计费（`modelproxy`）、文生图/视频、小红书运行时、Agent 模板、Skill/MCP 与人工确认流 | [协同指南](../guides/channels-and-collaboration.md) · [能力配置](../guides/employees-and-capabilities.md) |
| **Apache-2.0 协议，Fork 改前端即交付** | 底层运行基座与上层界面完全解耦；无商业限制，可直接 Fork 替换品牌与前端（或对接自建前端），快速交付企业级私有化 Agent 平台或垂直 Agent 应用 | [Fork 与二次开发指南](../forking-guide.md) · [LICENSE](../../LICENSE) |


## Fork 即用

HarnessRun 已将最难的 Agent 沙箱运行基座与企业级后端能力全部内置。**开发者直接 Fork 本仓库，只需改动前端**，即可快速交付企业级私有化部署 Agent 平台，或包装成自己的垂直领域 Agent 应用：

| 分层 | 直接复用 vs. 只需改动 | 入口位置 |
| --- | --- | --- |
| **直接复用（运行基座与企业后端）** | Rootless Podman / Process 双模式沙箱、多 Harness（Pi / Codex / Claude Code）、无状态横向扩容、故障接管与会话恢复、多租户工作区、人工审批、模型代理与飞书/钉钉/企微渠道 | [`agent-engine/`](../../agent-engine/README.md) · [`backend/`](../../backend/README.md) · [`event-hub/`](../../event-hub/README.md) |
| **路径 A：企业级私有化 Agent 平台** | Fork 后仅替换内置 Vue 3 工作台的品牌图标、文案与页面布局，单机或内网集群一键部署，直接服务企业内部团队或政企私有化客户 | [`web/public/brand/`](../../web/public/brand/) · [`web/src/direction2/`](../../web/src/direction2/) |
| **路径 B：垂直 Agent 应用 / 商业 SaaS** | 完整保留后端与沙箱引擎，通过解耦的标准 REST + SSE 接口接入你自己的 React / Next.js / Vue / 小程序前端，通过 `HARNESSRUN_WEB_DIR` 一键挂载 | [OpenAPI 契约](../../backend/contracts/openapi.yaml) · [Fork 与二次开发指南](../forking-guide.md) |


## 快速开始

### 方式一：本地开发启动（macOS / Linux，Process 模式）

```bash
git clone https://github.com/unrealm-ai/harnessrun.git
cd harnessrun
./start.sh
```

### 方式二：单服务器安全部署（Rootless Podman 沙箱模式）

```bash
./start.sh --host
```

### 方式三：多节点横向扩容集群

多副本无状态 `backend` + 多节点 `agent-engine`（Rootless Podman）+ 外部高可用 PostgreSQL + S3 / 共享存储，详见 [集群横向扩容指南](../scaling-and-cluster.md) 与 [`deploy/cluster/`](../../deploy/cluster/README.md)。

<details>
<summary>常用 <code>./start.sh</code> 命令、部署详情与 GHCR 多架构镜像</summary>

| 命令 | 说明 |
| --- | --- |
| `./start.sh` / `./start.sh up` | 拉取并启动最新已验证发行版 |
| `./start.sh --version v1.2.3` | 指定发行版 Tag 或完整 Git SHA 启动 |
| `./start.sh --host` | 服务器模式启动（手动注册管理员，启用 Rootless Podman 沙箱隔离） |
| `./start.sh up --build` | 从本地源码构建镜像用于开发调试 |
| `./start.sh status` | 查看容器运行状态与健康检查 |
| `./start.sh logs` | 查看退出码、OOM 状态、重启次数、错误分类与服务日志 |
| `./start.sh down` | 停止容器（保留数据库卷与 `~/.harnessrun` 持久目录） |

**多架构 GHCR 镜像（`linux/amd64` + `linux/arm64`）：**

| 镜像 | 内容 |
| --- | --- |
| `ghcr.io/unrealm-ai/harnessrun/backend` | 无状态 Backend 控制面与打包的 Web 控制台静态资源 |
| `ghcr.io/unrealm-ai/harnessrun/event-hub` | Event Hub 高可用服务、内嵌 PostgreSQL 迁移、定时调度与 IM 渠道连接 |
| `ghcr.io/unrealm-ai/harnessrun/agent-engine` | Agent Engine、Pi / Codex / Claude Code 运行时、受管 `harnessrun` CLI、Rootless Podman 与 Sandbox Runner |
| `ghcr.io/unrealm-ai/harnessrun/sandbox` | Podman 模式专用的独立 Sandbox Runner 与 builtin-mcp 镜像 |
| `ghcr.io/unrealm-ai/harnessrun/xhs-runtime` | 可选的小红书运行时镜像（按需启动） |

发行版标签规范详见 [docs/spec/tagged-multiarch-release.md](../spec/tagged-multiarch-release.md)。

</details>

---

## 系统架构
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../architecture/assets/architecture-dark.png" />
    <img src="../architecture/assets/architecture-zh.png" alt="HarnessRun 系统架构图：多实例横向扩展 Agent Engine 与 1:1 隔离的可替换 Harness / Code Sandbox 运行对" width="100%" />
  </picture>
</p>

> 更多架构与开发文档：[整体架构速览](../architecture/README.md) · [领域模型](../architecture/domain-model.md) · [会话生命周期](../architecture/conversation-lifecycle.md) · [Fork 与二次开发指南](../forking-guide.md) · [仓库文档索引](../README.md)

---

## 社区与贡献

- **代码与文档**：[GitHub 仓库](https://github.com/unrealm-ai/harnessrun) · [Fork 与二次开发](../forking-guide.md) · [集群横向扩容](../scaling-and-cluster.md) · [部署指南](../deployment.md) · [参与贡献](../../CONTRIBUTING.md)
- **问题反馈**：欢迎在 **[GitHub Issues](https://github.com/unrealm-ai/harnessrun/issues)** 提交 Bug、架构建议或分享你基于 HarnessRun 打造的产品。
- **安全指南**：公网或企业多租户部署前请务必阅读 [SECURITY.md](../../SECURITY.md)。

<a href="https://github.com/unrealm-ai/harnessrun/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=unrealm-ai/harnessrun" alt="HarnessRun 贡献者" />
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

## 开源许可

本项目采用标准 **[Apache License 2.0](../../LICENSE)** 开源协议。你可以自由 Fork、修改、私有化自托管、去除或替换品牌，并基于 HarnessRun 构建和运营自己的商业或 SaaS 服务。第三方组件声明见 [NOTICE](../../NOTICE)。
