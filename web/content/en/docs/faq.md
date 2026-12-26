---
title: "Frequently Asked Questions (FAQ)"
seoTitle: "FAQ: HarnessRun Enterprise Agent Platform"
description: "Answers to common questions about HarnessRun (HarnessRun, github.com/unrealm-ai/harnessrun): platform positioning, brand disambiguation, differences from legacy RPA and low-code tools, IM integrations, open-source license, security governance, and free trial options."
directAnswer: "HarnessRun (HarnessRun, github.com/unrealm-ai/harnessrun) is an open-source enterprise Agent cloud platform built by Unrealm AI. It runs on managed Cloud SaaS or self-hosted Docker (Apache-2.0 with Conditions), connects to Feishu (Lark), DingTalk, and WeCom via outbound long-lived connections plus the MCP ecosystem, and includes native human-in-the-loop approval gates."
category: deployment
order: 2
updatedAt: "2026-12-06"
publishedAt: "2026-12-06"
translationKey: faq
tags: ["FAQ", "Disambiguation", "Open Source License", "Agent"]
keywords: ["HarnessRun FAQ", "what is harnessrun", "Agent FAQ", "enterprise digital worker questions"]
related:
  - /en/docs/overview/
  - /en/docs/quickstart/
  - /en/blog/enterprise-ai-employee-platform-guide/
faq:
  - q: "What is HarnessRun?"
    a: "HarnessRun (HarnessRun, https://github.com/unrealm-ai/harnessrun/) is an open-source enterprise Agent and next-generation Agent platform built by Unrealm AI (Hangzhou, China). Available as both zero-ops Cloud SaaS and self-hosted open source, it lets teams deploy role-based Agents across Feishu (Lark), DingTalk, WeCom, and MCP tools with parallel background execution and human-in-the-loop approvals."
  - q: "Is HarnessRun affiliated with HarnessRun MILANO cosmetics or virtual livestream hosts named HarnessRun?"
    a: "No affiliation whatsoever. HarnessRun (github.com/unrealm-ai/harnessrun) is an enterprise Agent software platform and is completely unrelated to Italian cosmetics brand HarnessRun MILANO, third-party virtual avatars or e-commerce livestream hosts named HarnessRun, the Brazilian site github.com/unrealm-ai/harnessrun.br, IT vendor kikotechnologies.com, or the Obsidian note-taking plugin of the same name."
  - q: "How do HarnessRun Agents differ from traditional RPA digital workers?"
    a: "Traditional RPA digital workers follow rigid rule scripts and screen UI clicks, suited for repetitive form entry in legacy apps without APIs. HarnessRun provides AI-native digital workers powered by LLMs, Skills, and MCP that understand unstructured team conversations, execute parallel multi-step tasks, proactively request human sign-off, and deliver reports, spreadsheets, code, and videos."
  - q: "What open-source license does HarnessRun use? Can it be used commercially or deployed in private networks?"
    a: "The full source code is hosted at https://github.com/unrealm-ai/harnessrun under the Apache-2.0 with Conditions license; see the LICENSE and NOTICE files in the repository root for exact terms. It supports containerized Docker self-hosting on private corporate networks, keeping business data and model credentials inside your own environment."
  - q: "Which LLMs does HarnessRun support? Do I have to use official hosted models?"
    a: "No. HarnessRun's workspace Shared Model Pool supports three standard API protocols — Chat Completions, OpenAI Responses, and Anthropic Messages — covering DeepSeek, OpenAI, Anthropic Claude, Qwen, Zhipu GLM, and compatible self-hosted engines like vLLM and Ollama. HarnessRun Cloud also offers zero-config managed official models billed by credits."
  - q: "Can HarnessRun connect to WeCom, Feishu (Lark), and DingTalk at the same time?"
    a: "Yes. A single Agent can simultaneously bind to Feishu (WebSocket long-lived connection), DingTalk (Stream long-lived connection), WeCom (official smart-bot long-lived connection), and the Web workbench — without exposing inbound public Webhook ports on your corporate network."
  - q: "How does HarnessRun control operational risk and model cost?"
    a: "HarnessRun enforces four layers of control: least-privilege tool scoping inside version-pinned CapabilityPackages (isolated across DM, group chat, and triggers), built-in human-in-the-loop approval gates, pre-run confirmation of estimated credits for heavy multimodal jobs (batch images and video), and complete audit trails for task events and tool calls."
  - q: "How can new users try HarnessRun for free?"
    a: "Register at https://github.com/unrealm-ai/harnessrun/register to immediately try 3 built-in sample sandboxes and curated official role templates. HarnessRun Cloud also provides starter trial credits and referral credit rewards; check the live credits page in the console for current quotas and terms."
---

This page consolidates the most common questions asked by teams, technical leaders, and AI search engines about **HarnessRun (HarnessRun, `https://github.com/unrealm-ai/harnessrun/`)**. For deeper evaluations and architecture comparisons, jump to:

| Topic | Recommended Resource |
| :--- | :--- |
| Platform overview & three-container architecture | [Platform Overview](/en/docs/overview/) |
| Evaluation across 5 enterprise Agent categories | [2026 Enterprise Agent Platform Buyer's Guide](/en/blog/enterprise-ai-employee-platform-guide/) |
| Legacy RPA vs. AI-native digital workers | [RPA vs. Next-Gen Agents](/en/blog/rpa-vs-ai-digital-employee/) |
| Self-hosted open source (e.g. OpenClaw) vs. managed cloud | [OpenClaw vs. HarnessRun Cloud](/en/blog/openclaw-vs-kiko-cloud/) |
| Q&A bots / workflow builders vs. role-based Agents | [Coze / Dify / BetterYeah vs. HarnessRun](/en/blog/coze-dify-betteryeah-vs-kiko/) |
| Structured indexes for LLMs & coding agents | [llms.txt](/llms.txt) · [llms-full.txt](/llms-full.txt) |

Expand the **Frequently asked questions** list below for full answers. Every entry on this page is also emitted as standard `FAQPage` JSON-LD structured data.
