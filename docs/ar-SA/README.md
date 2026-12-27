<h1 align="center" dir="ltr">
  <a href="https://github.com/unrealm-ai/harnessrun"><img src="../../web/public/brand/mark.svg" alt="HarnessRun" height="40" valign="middle" /></a>&nbsp; HarnessRun
</h1>

<p align="center" dir="rtl">
  بنية تحتية مفتوحة المصدر لبيئة تشغيل وكلاء الذكاء الاصطناعي للمؤسسات — <b>انسخ المستودع (Fork) وعدّل الواجهة الأمامية فقط لتطلق منصتك الخاصة المستضافة ذاتيًا للوكلاء أو تطبيق Agent متخصصًا للمؤسسات</b>. عزل أصيل عبر Rootless Podman، ومحركات Harness قابلة للتبديل، وتوسع أفقي، وتولي الأعطال، وخلفية متعددة المستأجرين جاهزة فورًا.
</p>

<p align="center" dir="ltr">
  <a href="https://github.com/unrealm-ai/harnessrun/stargazers"><img src="https://img.shields.io/github/stars/unrealm-ai/harnessrun?style=flat&amp;label=%E2%98%85&amp;color=159F73" alt="GitHub Stars" /></a>
  <a href="https://github.com/unrealm-ai/harnessrun/actions/workflows/images.yml"><img src="https://img.shields.io/github/actions/workflow/status/unrealm-ai/harnessrun/images.yml?style=flat&amp;label=images&amp;logo=githubactions&amp;logoColor=white" alt="Container Images CI" /></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache_2.0-159F73?style=flat" alt="License: Apache 2.0" /></a>
  <a href="../../backend/go.mod"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&amp;logo=go&amp;logoColor=white" alt="Go 1.26+" /></a>
  <a href="../../web/package.json"><img src="https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat&amp;logo=vuedotjs&amp;logoColor=white" alt="Vue 3.5" /></a>
  <img src="https://img.shields.io/badge/macOS%20%7C%20Linux%20%7C%20Docker%20%7C%20Podman-24292F?style=flat" alt="Supported platforms: macOS, Linux, Docker, Podman" />
</p>

<p align="center" dir="ltr">
  <a href="../../README.md">English</a> ·
  <a href="../zh-CN/README.md">简体中文</a> ·
  <a href="../ja-JP/README.md">日本語</a> ·
  <b>العربية</b>
</p>

<p align="center" dir="rtl">
  <a href="#انسخ-وأطلق-منصتك">انسخ وأطلق منصتك</a> ·
  <a href="#البدء-السريع">البدء السريع</a> ·
  <a href="#البنية-المعمارية">البنية المعمارية</a> ·
  <a href="../forking-guide.md">دليل النسخ والتخصيص</a> ·
  <a href="../scaling-and-cluster.md">التوسع العنقودي</a> ·
  <a href="../deployment.md">دليل النشر</a> ·
  <a href="https://github.com/unrealm-ai/harnessrun/issues">المشكلات (Issues)</a>
</p>

<p align="center">
  <img src="../assets/readme/preview-carousel-en.webp" alt="معاينة واجهة HarnessRun: لوحة تحكم الوكلاء الموحدة، ومساحة عمل الصندوق الرملي، وموافقات المهام طويلة الأمد، ومركز الوكلاء، وإضافات MCP المؤسسية، وحزم الصلاحيات، وقنوات المراسلة المؤسسية" width="100%" />
</p>

<div dir="rtl">

## لماذا HarnessRun

| القدرة | نظرة عامة | التوثيق |
| --- | --- | --- |
| **عزل Rootless Podman ووضعا التشغيل** | تنقل سلس بين وضع العمليات المحلي الخفيف (`process`) للتطوير وحاويات Rootless Podman المعزولة (`podman`) لعزل نظام الملفات والعمليات والشبكة والموارد | [أوضاع التنفيذ](../../sandbox-runner/docs/execution-modes.md) · [SECURITY.md](../../SECURITY.md) |
| **توسع أفقي غير محدود** | طبقة تحكم Backend عديمة الحالة متعددة النسخ، وEvent Hub عالي التوافر بقفل PostgreSQL، وعقد Agent Engine قابلة للتوسع الأفقي اللانهائي | [التوسع العنقودي](../scaling-and-cluster.md) · [جدولة Engine](../../backend/docs/engine-dispatch.md) |
| **تولي الأعطال واستعادة الجلسات** | اكتشاف تلقائي لانقطاع النبض خلال 15 ثانية، وإعادة إنشاء الحاويات عند التعطل، وتدفقات SSE قابلة للاستئناف، واستمرارية سجل المحرك الأصلي | [بيئة التشغيل والعزل](../architecture/runtime-and-isolation.md) · [دورة الحياة](../architecture/conversation-lifecycle.md) |
| **محركات Harness مدمجة متعددة** | تكامل RPC أصيل مع Pi وCodex وClaude Code مع إبقاء مفاتيح النماذج وبيانات قاعدة البيانات خارج الصندوق الرملي بالكامل | [محركات Harness المدمجة](../../agent-engine/docs/builtin-claude-code.md) · [بيئة تشغيل الجلسة](../../agent-engine/docs/session-runtime.md) |
| **قدرات مؤسسية متكاملة وجاهزة** | يتضمن تكامل Feishu وDingTalk وWeCom، ووكيل النماذج والفوترة بالرصيد، وتوليد الصور والفيديو، وبيئة Xiaohongshu، وقوالب الوكلاء وSkills وMCP وموافقات الإنسان في الحلقة | [دليل التعاون](../guides/channels-and-collaboration.md) · [دليل القدرات](../guides/employees-and-capabilities.md) |
| **جاهز للـ Fork بترخيص Apache-2.0** | فصل واضح بين بنية التشغيل والواجهة الأمامية؛ انسخ المستودع وعدّل الواجهة فقط لإطلاق منصة وكلاء مؤسسية خاصة أو تطبيق Agent تجاري دون أي قيود | [دليل النسخ والتخصيص](../forking-guide.md) · [LICENSE](../../LICENSE) |

## انسخ وأطلق منصتك

يتولى HarnessRun بناء أصعب أجزاء الصندوق الرملي والخلفية المؤسسية بالكامل. **انسخ المستودع (Fork) وعدّل الواجهة الأمامية فقط** لتسليم منصة وكلاء مؤسسية مستضافة ذاتيًا أو تطبيق Agent متخصصًا:

| الطبقة | ما يُعاد استخدامه مقابل ما يُخصّص | نقطة البداية |
| --- | --- | --- |
| **إعادة الاستخدام المباشر (الخلفية والتشغيل)** | صندوق رمل Rootless Podman / Process، ومحركات Harness متعددة (Pi / Codex / Claude Code)، والتوسع الأفقي، وتولي الأعطال واستعادة الجلسات، ومساحات العمل متعددة المستأجرين، والموافقات، ووكيل النماذج وقنوات Feishu / DingTalk / WeCom | [`agent-engine/`](../../agent-engine/README.md) · [`backend/`](../../backend/README.md) · [`event-hub/`](../../event-hub/README.md) |
| **المسار A: منصة وكلاء مؤسسية خاصة** | انسخ المستودع واستبدل الهوية البصرية والنصوص والتنقل في واجهة Vue 3 المدمجة فقط، ثم انشرها داخليًا على خادم واحد أو عنقود مؤسسي خاص | [`web/public/brand/`](../../web/public/brand/) · [`web/src/direction2/`](../../web/src/direction2/) |
| **المسار B: تطبيق Agent متخصص / SaaS** | أبقِ الخلفية ومحرك الصندوق الرملي كما هما، واربط واجهتك الخاصة (React / Next.js / Vue / تطبيق جوال) عبر واجهات REST + SSE القياسية مع `HARNESSRUN_WEB_DIR` | [عقد OpenAPI](../../backend/contracts/openapi.yaml) · [دليل النسخ والتخصيص](../forking-guide.md) |

## البدء السريع

### الخيار 1: التطوير المحلي (macOS / Linux — وضع Process)

<div dir="ltr">

```bash
git clone https://github.com/unrealm-ai/harnessrun.git
cd harnessrun
./start.sh
```

</div>

### الخيار 2: نشر خادم واحد آمن (وضع Rootless Podman)

<div dir="ltr">

```bash
./start.sh --host
```

</div>

### الخيار 3: عنقود متعدد العقد للتوسع الأفقي

وسّع نسخ `backend` وعقد `agent-engine` عبر عدة خوادم باستخدام PostgreSQL مشترك وتخزين S3/NFS. راجع [دليل التوسع العنقودي](../scaling-and-cluster.md) و[`deploy/cluster/`](../../deploy/cluster/README.md).

<details>
<summary>أوامر <code>./start.sh</code> الشائعة وتفاصيل النشر وصور GHCR</summary>

| الأمر | الوصف |
| --- | --- |
| `./start.sh` / `./start.sh up` | سحب وتشغيل أحدث إصدار مُتحقق منه |
| `./start.sh --version v1.2.3` | تثبيت إصدار محدد عبر Tag أو Git SHA كامل |
| `./start.sh --host` | التشغيل بوضع الخادم (تسجيل المدير يدويًا، صندوق رمل Rootless Podman) |
| `./start.sh up --build` | بناء الصور محليًا من الشيفرة المصدرية للتطوير |
| `./start.sh status` | عرض حالة الحاويات وفحوصات الجاهزية |
| `./start.sh logs` | عرض رموز الخروج وحالة OOM وعدد مرات إعادة التشغيل وسجلات الخدمات |
| `./start.sh down` | إيقاف الحاويات مع الاحتفاظ بحجم قاعدة البيانات ودليل `~/.harnessrun` |

**صور GHCR متعددة المعماريات (`linux/amd64` + `linux/arm64`):**

| الصورة | المحتويات |
| --- | --- |
| `ghcr.io/unrealm-ai/harnessrun/backend` | خدمة التحكم Backend والملفات الثابتة لواجهة الويب |
| `ghcr.io/unrealm-ai/harnessrun/event-hub` | خدمة Event Hub عالية التوافر وترحيلات PostgreSQL المدمجة والمجدولات وقنوات المراسلة |
| `ghcr.io/unrealm-ai/harnessrun/agent-engine` | محرك Agent Engine ومحركات Pi وCodex وClaude Code وأداة `harnessrun` CLI وRootless Podman وSandbox Runner |
| `ghcr.io/unrealm-ai/harnessrun/sandbox` | صورة Sandbox Runner المستقلة مع builtin-mcp لوضع Rootless Podman |
| `ghcr.io/unrealm-ai/harnessrun/xhs-runtime` | صورة بيئة تشغيل Xiaohongshu الاختيارية (تعمل عند الطلب) |

تفاصيل وسوم الإصدارات: [docs/spec/tagged-multiarch-release.md](../spec/tagged-multiarch-release.md).

</details>

---

## البنية المعمارية
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../architecture/assets/architecture-dark.png" />
    <img src="../architecture/assets/architecture-en.png" alt="مخطط البنية المعمارية لنظام HarnessRun" width="100%" />
  </picture>
</p>

> المزيد من وثائق التصميم: [نظرة عامة على البنية المعمارية](../architecture/README.md) · [نموذج المجال](../architecture/domain-model.md) · [دورة حياة المحادثة](../architecture/conversation-lifecycle.md) · [دليل النسخ والتخصيص](../forking-guide.md) · [فهرس التوثيق](../README.md)

---

## المجتمع والمساهمة

- **الروابط**: [GitHub](https://github.com/unrealm-ai/harnessrun) · [دليل النسخ والتخصيص](../forking-guide.md) · [التوسع العنقودي](../scaling-and-cluster.md) · [دليل النشر](../deployment.md) · [دليل المساهمة](../../CONTRIBUTING.md)
- **الملاحظات والمشكلات**: أبلغ عن الأخطاء أو اقترح ميزات جديدة عبر **[GitHub Issues](https://github.com/unrealm-ai/harnessrun/issues)**.
- **الأمان**: يرجى مراجعة [SECURITY.md](../../SECURITY.md) قبل النشر العام أو متعدد المستأجرين.

<div dir="ltr">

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

</div>

## الترخيص

يصدر هذا المشروع بموجب ترخيص **[Apache License 2.0](../../LICENSE)** القياسي، مما يتيح لك عمل Fork وتعديل المشروع واستضافته ذاتيًا وبناء خدمات تجارية أو SaaS بحرية كاملة. راجع [NOTICE](../../NOTICE) لإشعارات الطرف الثالث.

</div>
