<h1 align="center">
  <a href="https://github.com/unrealm-ai/harnessrun"><img src="../../web/public/brand/mark.svg" alt="HarnessRun" height="40" valign="middle" /></a>&nbsp; HarnessRun
</h1>

<p align="center">
  開発者向けのエンタープライズオープンソース Agent ランタイム基盤 — <b>このリポジトリを Fork し、フロントエンドを変更するだけで、独自のエンタープライズ向けオンプレミス Agent プラットフォームや専用 Agent アプリとしてすぐに出荷できます</b>。Rootless Podman 隔離、差し替え可能な Harness、水平スケール、フェイルオーバー、マルチテナントバックエンドを標準搭載。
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
  <a href="../zh-CN/README.md">简体中文</a> ·
  <b>日本語</b> ·
  <a href="../ar-SA/README.md">العربية</a>
</p>

<p align="center">
  <a href="#fork-してすぐ製品化">Fork してすぐ製品化</a> ·
  <a href="#クイックスタート">クイックスタート</a> ·
  <a href="#アーキテクチャ">アーキテクチャ</a> ·
  <a href="../forking-guide.md">Fork ガイド</a> ·
  <a href="../scaling-and-cluster.md">クラスタ拡張</a> ·
  <a href="../deployment.md">デプロイガイド</a> ·
  <a href="https://github.com/unrealm-ai/harnessrun/issues">Issues</a>
</p>

<p align="center">
  <img src="../assets/readme/preview-carousel-en.webp" alt="HarnessRun 画面プレビュー：統合 Agent コンソール、サンドボックスワークベンチ、長時間タスク承認、Agent ハブ、エンタープライズ MCP プラグイン、シーン別権限パッケージ、マルチ IM 連携" width="100%" />
</p>


## 主な特徴

| 機能 | 概要 | ドキュメント |
| --- | --- | --- |
| **Rootless Podman とデュアル実行モード** | 軽量ローカル `process` モード（macOS/Linux 開発）と Rootless `podman` コンテナ隔離（ファイルシステム・プロセス・ネットワーク・リソース制限）をシームレスに切替 | [実行モード](../../sandbox-runner/docs/execution-modes.md) · [SECURITY.md](../../SECURITY.md) |
| **単一サーバーから無限の水平スケール** | ステートレスな複数レプリカ Backend、PostgreSQL Advisory Lock による HA Event Hub、世代管理付きで水平拡張できる Agent Engine クラスタ | [クラスタ拡張](../scaling-and-cluster.md) · [Engine スケジューリング](../../backend/docs/engine-dispatch.md) |
| **フェイルオーバーとセッション復旧** | 15 秒のハートビート途絶検知・コンテナ異常復旧・他ノード引き継ぎ・カーソル再開可能な SSE・ネイティブ Harness 履歴の継続復旧 | [ランタイムと隔離](../architecture/runtime-and-isolation.md) · [ライフサイクル](../architecture/conversation-lifecycle.md) |
| **複数の組み込み Harness** | Pi、Codex、Claude Code をネイティブ RPC 統合。モデルキーや DB 認証情報は Engine 側に厳格隔離し、サンドボックス内へ渡しません | [組み込み Harness](../../agent-engine/docs/builtin-claude-code.md) · [Session ランタイム](../../agent-engine/docs/session-runtime.md) |
| **すぐに使えるエンタープライズ機能群** | Feishu（Lark）・DingTalk・WeCom 連携、Model Proxy とクレジット課金、画像/動画生成、Xiaohongshu ランタイム、Agent テンプレート、Skills・MCP、承認ワークフローを標準装備 | [連携ガイド](../guides/channels-and-collaboration.md) · [機能設定ガイド](../guides/employees-and-capabilities.md) |
| **Apache-2.0 で Fork して即出荷** | ランタイム基盤とフロントエンドを疎結合に分離。商用制限なしの Apache-2.0 のまま Fork し、フロントエンドを変えるだけで自社プライベート Agent 基盤や専用 Agent アプリを構築可能 | [Fork ガイド](../forking-guide.md) · [LICENSE](../../LICENSE) |


## Fork してすぐ製品化

HarnessRun は構築が難しいサンドボックス基盤とエンタープライズバックエンドをすべて内蔵しています。**リポジトリを Fork してフロントエンドをカスタマイズするだけ**で、エンタープライズ向けプライベート Agent プラットフォームや特化型 Agent アプリを短期間で提供できます：

| レイヤー | そのまま再利用 vs. カスタマイズ対象 | 入口 |
| --- | --- | --- |
| **そのまま再利用（基盤＆バックエンド）** | Rootless Podman / Process サンドボックス、マルチ Harness（Pi / Codex / Claude Code）、水平スケール制御面、フェイルオーバー・セッション復旧、マルチテナント権限・承認、モデルプロキシ、Feishu / DingTalk / WeCom 連携 | [`agent-engine/`](../../agent-engine/README.md) · [`backend/`](../../backend/README.md) · [`event-hub/`](../../event-hub/README.md) |
| **ルート A：エンタープライズ向けプライベート Agent 基盤** | Fork 後に同梱の Vue 3 コンソールのブランド・文言・画面構成のみを差し替え、単一サーバーまたは社内閉域クラスタへそのままデプロイ | [`web/public/brand/`](../../web/public/brand/) · [`web/src/direction2/`](../../web/src/direction2/) |
| **ルート B：特化型 Agent アプリ / 商用 SaaS** | バックエンドとサンドボックスはそのまま維持し、標準 REST + SSE API 経由で独自の React / Next.js / Vue / モバイル UI を接続して `HARNESSRUN_WEB_DIR` で配信 | [OpenAPI 仕様](../../backend/contracts/openapi.yaml) · [Fork ガイド](../forking-guide.md) |


## クイックスタート

### 方法 1：ローカル開発起動（macOS / Linux・Process モード）

```bash
git clone https://github.com/unrealm-ai/harnessrun.git
cd harnessrun
./start.sh
```

### 方法 2：単一サーバー本番デプロイ（Rootless Podman 隔離）

```bash
./start.sh --host
```

### 方法 3：マルチノード水平クラスタ

共有 PostgreSQL と S3/NFS ストレージ上で `backend` と `agent-engine` ノードを水平拡張できます。詳細は [クラスタ拡張ガイド](../scaling-and-cluster.md) と [`deploy/cluster/`](../../deploy/cluster/README.md) を参照してください。

<details>
<summary>主な <code>./start.sh</code> コマンド、デプロイ詳細、GHCR マルチアーキテクチャイメージ</summary>

| コマンド | 説明 |
| --- | --- |
| `./start.sh` / `./start.sh up` | 最新の検証済みリリースを取得して起動 |
| `./start.sh --version v1.2.3` | 特定のリリース Tag または完全な Git SHA を指定して起動 |
| `./start.sh --host` | サーバーモードで起動（手動管理者登録・Rootless Podman サンドボックス） |
| `./start.sh up --build` | 開発用にローカルソースからイメージをビルド |
| `./start.sh status` | コンテナ状態とヘルスチェックを表示 |
| `./start.sh logs` | 終了コード、OOM 状態、再起動回数、エラー分類、サービスログを表示 |
| `./start.sh down` | コンテナを停止（DB ボリュームと `~/.harnessrun` データディレクトリは保持） |

**マルチアーキテクチャ GHCR イメージ（`linux/amd64` + `linux/arm64`）：**

| イメージ | 内容 |
| --- | --- |
| `ghcr.io/unrealm-ai/harnessrun/backend` | ステートレス Backend コントロールプレーンとバンドル済み Web コンソール |
| `ghcr.io/unrealm-ai/harnessrun/event-hub` | HA Event Hub サービス、組み込み PostgreSQL マイグレーション、スケジューラ、IM 連携 |
| `ghcr.io/unrealm-ai/harnessrun/agent-engine` | Agent Engine、Pi / Codex / Claude Code、管理対象 `harnessrun` CLI、Rootless Podman、Sandbox Runner |
| `ghcr.io/unrealm-ai/harnessrun/sandbox` | Rootless Podman モード向けスタンドアロン Sandbox Runner と builtin-mcp |
| `ghcr.io/unrealm-ai/harnessrun/xhs-runtime` | オプションの Xiaohongshu ランタイムイメージ（オンデマンド起動） |

リリースタグの詳細：[docs/spec/tagged-multiarch-release.md](../spec/tagged-multiarch-release.md)

</details>

---

## アーキテクチャ
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../architecture/assets/architecture-dark.png" />
    <img src="../architecture/assets/architecture-en.png" alt="HarnessRun システムアーキテクチャ図" width="100%" />
  </picture>
</p>

> 詳細設計ドキュメント：[アーキテクチャ概要](../architecture/README.md) · [ドメインモデル](../architecture/domain-model.md) · [会話ライフサイクル](../architecture/conversation-lifecycle.md) · [Fork ガイド](../forking-guide.md) · [ドキュメント一覧](../README.md)

---

## コミュニティとコントリビューション

- **リンク**：[GitHub](https://github.com/unrealm-ai/harnessrun) · [Fork ガイド](../forking-guide.md) · [クラスタ拡張](../scaling-and-cluster.md) · [デプロイガイド](../deployment.md) · [コントリビューションガイド](../../CONTRIBUTING.md)
- **フィードバック**：バグ報告や機能要望は **[GitHub Issues](https://github.com/unrealm-ai/harnessrun/issues)** へお寄せください。
- **セキュリティ**：公開またはマルチテナント運用前に [SECURITY.md](../../SECURITY.md) をご確認ください。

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

## ライセンス

標準の **[Apache License 2.0](../../LICENSE)** の下で公開されています。個人利用、企業内セルフホスト、ホワイトラベル、商用 SaaS サービス開発のための Fork・改変が自由に可能です。サードパーティ帰属表示は [NOTICE](../../NOTICE) を参照してください。
