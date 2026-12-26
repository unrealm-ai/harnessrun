# Fork 与二次开发指南（Forking & Customization Guide）

HarnessRun 采用标准 **[Apache License 2.0](../LICENSE)** 开源协议，无商业 SaaS 或品牌保留限制。本文说明技术团队如何直接 Fork 本仓库，保留经过生产验证的 Agent 运行底座（Rootless Podman 沙箱、双运行模式、任务调度、故障接管与会话恢复），快速替换品牌、业务逻辑与前端，打包发布自己的商业或私有 Agent 产品。

---

## 1. 仓库分层：哪些属于底座，哪些适合你直接定制

| 分层 | 目录 | 建议策略 |
| --- | --- | --- |
| **Agent 运行与沙箱底座** | [`agent-engine/`](../agent-engine/) · [`sandbox-runner/`](../sandbox-runner/) · [`contracts/environment/`](../contracts/environment/) | **直接复用并跟进上游更新**（多 Harness RPC、Rootless Podman / Process 双模式、11 个内置文件/Bash MCP 工具、进程账本、会话恢复） |
| **控制面与调度核心** | [`backend/internal/manager/`](../backend/internal/manager/) · [`event-hub/`](../event-hub/) | **核心复用**（无状态多副本控制面、代次调度与故障接管、可靠事件流 SSE、PG Advisory Lock 全局单活与统一迁移） |
| **内置企业业务层** | [`backend/internal/platform/`](../backend/internal/platform/) · [`backend/internal/webgw/`](../backend/internal/webgw/) | **按需定制或裁剪**（工作区与认证、模型代理与积分计费 `modelproxy`、飞书/钉钉/企微渠道、文生图/视频、小红书运行时、模板市场、Webhook/MCP 网关） |
| **模型提示词与工具契约** | [`contracts/prompts/`](../contracts/prompts/) · [`contracts/mcp/`](../contracts/mcp/) | **按你的垂直场景微调**（系统提示词、受管 CLI 帮助与边界说明） |
| **前端工作台与落地页** | [`web/`](../web/) · [`landing.html`](../landing.html) · [`landing.en.html`](../landing.en.html) | **直接二开换肤，或彻底替换为你自己的 React / Next.js / Vue / 小程序前端** |

---

## 2. 10 分钟完成品牌替换（White-Label）

如果你想保留现有全栈功能并快速换成自己的品牌：

1. **替换视觉图标**：覆盖 [`web/public/brand/`](../web/public/brand/) 中的 `mark.svg`、`favicon.svg`、`logo-horizontal.svg`、`og-cover.png`。
2. **替换产品名与双语文案**：
   - 修改 [`web/src/direction2/product-brand.ts`](../web/src/direction2/product-brand.ts)
   - 修改 [`web/src/direction2/i18n/locales/zh-CN/common.ts`](../web/src/direction2/i18n/locales/zh-CN/common.ts) 与 [`en-US/common.ts`](../web/src/direction2/i18n/locales/en-US/common.ts) 中的 `brand.*` 字段
   - 修改 [`web/index.html`](../web/index.html) 的标题与元数据
3. **动态站点设置（免改代码）**：部署后进入控制台「平台管理 - 站点配置 / 落地页」，可直接在数据库中配置自定义站点联系信息、二维码与自定义落地页。

---

## 3. 替换或重构上层前端

`backend` 通过统一的 REST + SSE 接口（契约见 [`backend/contracts/openapi.yaml`](../backend/contracts/openapi.yaml)）对外提供能力，前端静态产物仅通过环境变量 `HARNESSRUN_WEB_DIR` 挂载，**与后端控制面完全解耦**。

你可以选择两种方式：
- **渐进式定制（推荐起步）**：直接基于 [`web/src/direction2/`](../web/src/direction2/) 修改页面布局、隐藏不需要的内置导航项或替换首页。
- **完全自建前端（React / Next.js / 独立 App）**：直接对接以下核心会话接口即可驱动整个 Agent 运行时与 Rootless Podman 沙箱：

```text
POST /api/v1/workspaces/{W}/conversations           # 创建会话容器
POST /api/v1/workspaces/{W}/sessions                # 创建主对话或后台任务 Session 并提交首条 Input
POST /api/v1/workspaces/{W}/sessions/{S}/inputs     # 追加输入（支持 steer / queue 与幂等键）
GET  /api/v1/workspaces/{W}/sessions/{S}/events     # 拉取可靠历史事件与高水位游标
GET  /api/v1/workspaces/{W}/sessions/{S}/events/stream  # SSE 实时事件流（支持 Last-Event-ID 断线续读）
POST /api/v1/workspaces/{W}/sessions/{S}/stop       # 精确停止单个 Session 及其后台进程
POST /api/v1/workspaces/{W}/conversations/{C}/archive   # 三层停稳校验并回收环境容器
```

详细接口契约见 [`backend/docs/http-api.md`](../backend/docs/http-api.md) 与 [`backend/docs/session-events.md`](../backend/docs/session-events.md)。

---

## 4. 扩展自定义 Skill、MCP 工具与 Harness

### 4.1 接入自定义远程 MCP 与 Skill
- **运行时动态注册（零代码）**：在工作台「资源库」直接添加任意远程 HTTPS MCP Server（支持 `none` / `api_key` / `bearer` / `oauth`）与自定义 Skill 包，并按私聊/群聊/触发器配置授权边界。
- **内置官方目录（随镜像发布）**：在 [`backend/internal/platform/service/catalog/`](../backend/internal/platform/service/catalog/) 添加你的行业模板、Skill 与插件定义，并同步更新 `manifest.json`，部署后执行 `sync-catalog` 即可入库。

### 4.2 扩展沙箱镜像内的运行环境与 CLI
- 生产容器沙箱由 [`agent-engine/Dockerfile`](../agent-engine/Dockerfile) 中的 `sandbox` 阶段构建。
- 如需为你的行业 Agent 预装专用 CLI、Python/Node 包、SDK 或内网工具，只需在该 `sandbox` 阶段追加安装步骤，并通过 `HARNESSRUN_SANDBOX_IMAGE` 指向你构建的私有镜像。

### 4.3 调整或替换上层业务模块
- **认证与多租户**：认证与工作区成员管理集中在 `backend/internal/platform/service/auth*.go` 与 `workspace*.go`，可无缝接入企业 OIDC / SSO / 自建账号体系。
- **计费与模型代理**：官方模型代理与积分流水集中在 `backend/internal/platform/modelproxy/`，可按你的商业模式调整定价策略或对接外部支付网关。
- **企业 IM 与 Webhook**：飞书/钉钉/企微长连接位于 `event-hub/internal/channel/`；通用外部事件入口位于 `POST /api/triggers/events/{trigger_id}`，可将任意 ERP / CRM / CI / 工单系统的 Webhook 转化为沙箱 Agent 任务。

---

## 5. 二次开发验收清单

完成自定义改动后，使用仓库内置门禁验证架构完整性：

```bash
# 静态检查（Go lint + OpenAPI 契约 + GitHub Actions）
make lint

# 多语言与目录一致性检查
make check-i18n

# 前端类型检查、单测与生产构建
(cd web && npm run typecheck && npm test && npm run build)

# 核心运行时与数据库回归测试（需隔离的 PostgreSQL 16 测试库）
EVENT_HUB_TEST_DSN='postgres://localhost:5432/postgres?sslmode=disable' make check COMPONENT=event-hub
BACKEND_TEST_DATABASE_URL='postgres://localhost:5432/postgres?sslmode=disable' make check COMPONENT=backend
```
