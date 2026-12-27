<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { useMessage } from 'naive-ui';
import HomeTopBar from './HomeTopBar.vue';
import HomeFooter from './HomeFooter.vue';
import HomeEmployeeOrbit, { type HeroOrbitEmployee } from './HomeEmployeeOrbit.vue';
import HomeMissionTheater from './HomeMissionTheater.vue';
import HomeTemplateDrawer from './HomeTemplateDrawer.vue';
import HomeArchitectureMatrix from './HomeArchitectureMatrix.vue';
import AgentTechBadge from './AgentTechBadge.vue';
import { useI18n } from '../../i18n';
import { getIndustryDef } from '../../constants/market-taxonomy';
import { templatesApi, type AgentTemplate } from '../../api/templates';
import { agentsApi, type Agent } from '../../api/agents';
import type { AssistantCard } from '../../api/assistant';
import { resolveDistinctTemplateAvatars, type UserProfile, type WorkspaceInfo } from '../../types';
import {
  SELF_HOST_COMMAND, fromAgentTemplate, loadHomeMedia, matchTemplates, officialCatalogCounts,
  pickText, readHomeTheme, saveHomeTheme, takeHomeIntent,
  type HomeHeroVariant, type HomeIntent, type HomeMedia, type HomeTemplate, type HomeTemplateLaunch, type HomeTheme, type ScenarioKey,
} from '../../api/home';

const props = defineProps<{
  guest: boolean;
  authOpen?: boolean | undefined;
  heroVariant?: HomeHeroVariant | undefined;
  initialSection?: string | undefined;
  user?: UserProfile | null | undefined;
  workspaces?: WorkspaceInfo[] | undefined;
  currentWorkspace?: WorkspaceInfo | null | undefined;
  assistantAgentId?: string | undefined;
  assistantCards?: AssistantCard[] | undefined;
  platformAdmin?: boolean | undefined;
  pendingApprovals?: number | undefined;
}>();
const emit = defineEmits<{
  requestAuth: [intent: HomeIntent | null, tab: 'login' | 'register', subjectName?: string];
  themeChange: [theme: HomeTheme];
  navigate: [view: string, param?: string, targetId?: string];
  openPlaza: [];
  openTemplate: [launch: HomeTemplateLaunch];
  openAssistant: [draft?: string];
  assistantDemo: [scenario: ScenarioKey];
  switchWorkspace: [id: string];
  logout: [];
}>();

const { t, locale } = useI18n();
const message = useMessage();
const root = ref<HTMLElement>();

// ---------- colour theme ----------
const theme = ref<HomeTheme>(readHomeTheme());
function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark';
  saveHomeTheme(theme.value);
  emit('themeChange', theme.value);
}
const theater = ref<InstanceType<typeof HomeMissionTheater>>();
const composerInput = ref<HTMLTextAreaElement>();

// ---------- media wall ----------
const media = ref<HomeMedia>({ rows: [], gallery: [] });
let mediaAbort: AbortController | undefined;
async function refreshMedia() {
  mediaAbort?.abort();
  const controller = mediaAbort = new AbortController();
  try {
    const value = await loadHomeMedia(controller.signal);
    if (!controller.signal.aborted) media.value = value;
  } catch {
    // The wall is decorative; a missing manifest leaves the hero on a plain background.
  }
}

// ---------- templates ----------
type Scope = 'official' | 'workspace';
const official = ref<AgentTemplate[]>([]);
const officialTotal = ref(0);
const workspace = ref<AgentTemplate[]>([]);
const loadState = ref<Record<Scope, 'idle' | 'loading' | 'ready' | 'error'>>({ official: 'idle', workspace: 'idle' });
const agents = ref<Agent[]>([]);
const agentsState = ref<'idle' | 'loading' | 'ready' | 'error'>('idle');
let dataAbort: AbortController | undefined;

const spreadTemplates = computed(() => {
  const rawOfficial = official.value.map(item => fromAgentTemplate(item, locale.value));
  const rawWorkspace = props.guest
    ? []
    : workspace.value.map(item => fromAgentTemplate(item, locale.value));
  const combined = [...rawOfficial, ...rawWorkspace];
  const avatars = resolveDistinctTemplateAvatars(
    combined,
    item => item.avatar,
    item => item.key || item.id,
  );
  const apply = (list: HomeTemplate[], offset: number) => list.map((item, idx) => {
    const avatar = avatars[offset + idx]!;
    return avatar === item.avatar ? item : { ...item, avatar };
  });
  return {
    official: apply(rawOfficial, 0),
    workspace: apply(rawWorkspace, rawOfficial.length),
  };
});
const officialTemplates = computed<HomeTemplate[]>(() => spreadTemplates.value.official);
const workspaceTemplates = computed<HomeTemplate[]>(() => spreadTemplates.value.workspace);
const allTemplates = computed(() => [...officialTemplates.value, ...workspaceTemplates.value]);
const hotTemplates = computed(() => officialTemplates.value.slice(0, 12));
const counts = officialCatalogCounts();
const industryLabel = (item: HomeTemplate) => {
  const def = getIndustryDef(item.industry, item.category);
  return def ? t(def.labelKey) : '';
};

async function loadGuestData() {
  dataAbort?.abort();
  const controller = dataAbort = new AbortController();
  const { signal } = controller;
  official.value = []; officialTotal.value = 0; workspace.value = []; agents.value = [];
  loadState.value = { official: 'loading', workspace: 'idle' };
  agentsState.value = 'idle';
  const query = new URLSearchParams({ page: '1', page_size: '50', sort_by: 'recommended' });
  try {
    const page = await templatesApi.listPublicOfficial(query, signal);
    if (!signal.aborted) {
      const items = Array.isArray(page?.items) ? page.items : [];
      official.value = items;
      officialTotal.value = typeof page?.total === 'number' ? page.total : items.length;
      loadState.value.official = 'ready';
    }
  } catch {
    if (!signal.aborted) loadState.value.official = 'error';
  }
}

async function loadSignedInData(workspaceId: string) {
  dataAbort?.abort();
  const controller = dataAbort = new AbortController();
  const { signal } = controller;
  official.value = []; officialTotal.value = 0; workspace.value = []; agents.value = [];
  loadState.value = { official: 'loading', workspace: 'loading' };
  agentsState.value = 'loading';
  const query = () => new URLSearchParams({ page: '1', page_size: '50', sort_by: 'recommended' });
  const settle = async <T,>(work: Promise<T>, apply: (value: T) => void, fail: () => void) => {
    try { const value = await work; if (!signal.aborted) apply(value); } catch { if (!signal.aborted) fail(); }
  };
  await Promise.all([
    settle(templatesApi.list(workspaceId, true, query(), signal), page => { official.value = page.items; officialTotal.value = page.total; loadState.value.official = 'ready'; }, () => { loadState.value.official = 'error'; }),
    settle(templatesApi.list(workspaceId, false, query(), signal), page => { workspace.value = page.items; loadState.value.workspace = 'ready'; }, () => { loadState.value.workspace = 'error'; }),
    settle(agentsApi.list(workspaceId, 1, signal), page => { agents.value = page.items.filter(agent => !agent.is_assistant); agentsState.value = 'ready'; }, () => { agentsState.value = 'error'; }),
  ]);
}
function retryTemplates() {
  if (props.guest) { void loadGuestData(); return; }
  if (props.currentWorkspace) void loadSignedInData(props.currentWorkspace.id);
}


// ---------- composer & matching ----------
const prompt = ref('');
const matches = ref<HomeTemplate[]>([]);
const matchOpen = ref(false);
const assistantReady = computed(() => !props.guest && Boolean(props.assistantAgentId));
const quickTasks = computed(() => [
  { key: 'reconcile', label: t('home.quick.reconcileLabel'), text: t('home.quick.reconcileText') },
  { key: 'brief', label: t('home.quick.briefLabel'), text: t('home.quick.briefText') },
  { key: 'content', label: t('home.quick.contentLabel'), text: t('home.quick.contentText') },
  { key: 'meeting', label: t('home.quick.meetingLabel'), text: t('home.quick.meetingText') },
]);
function previewMatch(text: string) {
  matches.value = matchTemplates(text, allTemplates.value);
  matchOpen.value = true;
}
function runMatch() {
  const text = prompt.value.trim();
  if (props.guest) {
    if (text) {
      previewMatch(text);
      emit('requestAuth', { kind: 'task', prompt: text }, 'register');
    } else {
      emit('requestAuth', null, 'register');
    }
    return;
  }
  if (!text) { message.info(t('home.composer.empty')); composerInput.value?.focus(); return; }
  previewMatch(text);
}
function useQuick(text: string) {
  prompt.value = text;
  if (props.guest) {
    previewMatch(text);
    return;
  }
  runMatch();
}
function dismissMatch() { matchOpen.value = false; matches.value = []; }
function onComposerKey(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) { event.preventDefault(); runMatch(); }
}
function toAssistant(text = prompt.value.trim(), subjectName?: string) {
  if (props.guest) { emit('requestAuth', { kind: 'task', prompt: text }, 'register', subjectName); return; }
  if (!assistantReady.value) { message.warning(t('home.match.assistantUnavailable')); return; }
  emit('openAssistant', text || undefined);
}

// ---------- hiring & drawer ----------
const drawerTemplate = ref<HomeTemplate | null>(null);
function openDrawer(item: HomeTemplate) { drawerTemplate.value = item; }
function closeDrawer() { drawerTemplate.value = null; }
/** Cards open the drawer, except when the click landed on one of their own buttons. */
function onCardClick(event: MouseEvent, item: HomeTemplate) {
  if ((event.target as HTMLElement | null)?.closest('button')) return;
  openDrawer(item);
}
function hire(item: HomeTemplate) {
  if (props.guest) {
    const intent: HomeIntent | null = item.id || item.key
      ? {
          kind: 'hire',
          ...(item.id ? { templateId: item.id } : {}),
          ...(item.key ? { templateKey: item.key } : {}),
        }
      : null;
    emit('requestAuth', intent, 'register', item.name);
    return;
  }
  if (!item.template) return;
  closeDrawer();
  emit('openTemplate', { templateId: item.template.id, official: item.source === 'official', action: 'create' });
}
function tryTemplate(item: HomeTemplate, text: string) {
  const value = text.trim();
  if (!value) return;
  if (props.guest) {
    emit('requestAuth', item.key ? { kind: 'task', prompt: value, templateKey: item.key } : { kind: 'task', prompt: value }, 'register', item.name);
    return;
  }
  if (!assistantReady.value) { message.warning(t('home.match.assistantUnavailable')); return; }
  closeDrawer();
  emit('openAssistant', value);
}
function templateByKey(key: string) { return officialTemplates.value.find(item => item.key === key); }
const contentEditor = computed(() => templateByKey('content-editor'));
function openGalleryItem(key: string) { const item = key ? templateByKey(key) : undefined; if (item) openDrawer(item); }

// ---------- sections & media actions ----------
function scrollToSection(id: string) {
  root.value?.querySelector<HTMLElement>(`#${id}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
}
function focusScenario(key: ScenarioKey) {
  theater.value?.focusScenario(key);
  scrollToSection('home-theater');
}
function onOrbitPreview(employee: HeroOrbitEmployee) {
  if (employee.template) { openDrawer(employee.template); return; }
  if (employee.scenario) { focusScenario(employee.scenario); return; }
  if (employee.hirePrompt) {
    prompt.value = employee.hirePrompt;
    composerInput.value?.focus();
  }
}
function onOrbitHire(employee: HeroOrbitEmployee) {
  if (!props.guest) {
    const existing = agents.value.find(agent => agent.enabled && agent.name === employee.fullName);
    if (existing) {
      go('chat', undefined, existing.id);
      return;
    }
  }
  if (employee.template) { hire(employee.template); return; }
  if (employee.hirePrompt) { toAssistant(employee.hirePrompt, employee.fullName); return; }
  emit('openPlaza');
}
function runReal(key: ScenarioKey) {
  if (props.guest) { emit('requestAuth', { kind: 'scenario', scenario: key }, 'register'); return; }
  if (!props.assistantCards?.some(card => card.key === key)) { message.warning(t('home.match.assistantUnavailable')); return; }
  emit('assistantDemo', key);
}
function customEmployee() {
  const text = t('home.custom.prompt');
  if (assistantReady.value) { emit('openAssistant', text); return; }
  prompt.value = text;
  scrollToSection('home-top');
  composerInput.value?.focus();
}
async function copyCommand() {
  try {
    await navigator.clipboard.writeText(SELF_HOST_COMMAND);
    message.success(t('home.selfhost.copied'));
  } catch {
    message.warning(t('home.selfhost.copyFailed'));
  }
}
function scrollRail(id: string, direction: 1 | -1) {
  const rail = root.value?.querySelector<HTMLElement>(`#${id}`);
  rail?.scrollBy({ left: direction * rail.clientWidth * 0.8, behavior: 'smooth' });
}

function go(view: string, param?: string, targetId?: string) { emit('navigate', view, param, targetId); }
function onHeaderHome(section?: string) { scrollToSection(section || 'home-top'); }

// ---------- guest perk ----------
const PERK_KEY = 'harnessrun:home-perk-dismissed';
const perkOpen = ref(false);
let perkTimer: ReturnType<typeof setTimeout> | undefined;
function dismissPerk() {
  perkOpen.value = false;
  try { sessionStorage.setItem(PERK_KEY, '1'); } catch { /* storage unavailable */ }
}

// ---------- scroll state: the perk only greets the first screen; back-to-top appears after it ----------
const scrolledPastHero = ref(false);
function onAnyScroll(event: Event) {
  const target = event.target;
  const top = target instanceof Element ? target.scrollTop : (document.scrollingElement?.scrollTop ?? 0);
  if (target instanceof Element && !target.contains(root.value ?? null)) return;
  scrolledPastHero.value = top > 480;
}

// ---------- restore work started before sign-in ----------
const pendingIntent = ref<HomeIntent>();
function restoreIntent() {
  const intent = pendingIntent.value;
  if (!intent) return;
  if (intent.kind === 'task') {
    pendingIntent.value = undefined;
    prompt.value = intent.prompt;
    runMatch();
    message.info(t('home.intent.restored'));
  } else if (intent.kind === 'hire') {
    if (loadState.value.official === 'loading' || loadState.value.official === 'idle') return;
    pendingIntent.value = undefined;
    const item = officialTemplates.value.find(entry =>
      (intent.templateId && entry.id === intent.templateId)
      || (intent.templateKey && entry.key === intent.templateKey),
    );
    if (item?.template) {
      hire(item);
    } else if (intent.templateId && loadState.value.official === 'ready' && officialTotal.value > officialTemplates.value.length) {
      closeDrawer();
      emit('openTemplate', { templateId: intent.templateId, official: true, action: 'create' });
    } else {
      message.warning(t('home.intent.templateMissing'));
    }
  } else if (props.assistantCards?.some(card => card.key === intent.scenario)) {
    pendingIntent.value = undefined;
    emit('assistantDemo', intent.scenario);
  }
}
watch(() => [loadState.value.official, props.assistantCards] as const, () => restoreIntent());
watch(allTemplates, list => {
  if (matchOpen.value && prompt.value.trim()) {
    matches.value = matchTemplates(prompt.value.trim(), list);
  }
});
let scenarioFallback: ReturnType<typeof setTimeout> | undefined;

// Declared after every ref it touches: the immediate run happens during setup.
watch(() => [props.guest, props.currentWorkspace?.id] as const, ([guest, id]) => {
  closeDrawer(); dismissMatch();
  if (guest) { void loadGuestData(); return; }
  if (id) void loadSignedInData(id);
}, { immediate: true });
watch(() => props.initialSection, section => {
  if (section) void nextTick(() => scrollToSection(section));
});

onMounted(() => {
  void refreshMedia();
  document.addEventListener('scroll', onAnyScroll, { capture: true, passive: true });
  if (props.initialSection) void nextTick(() => scrollToSection(props.initialSection!));
  if (props.guest) {
    let dismissed = false;
    try { dismissed = sessionStorage.getItem(PERK_KEY) === '1'; } catch { /* storage unavailable */ }
    if (!dismissed) perkTimer = setTimeout(() => { perkOpen.value = true; }, 700);
    return;
  }
  pendingIntent.value = takeHomeIntent();
  restoreIntent();
  if (pendingIntent.value?.kind === 'scenario') {
    const scenario = pendingIntent.value.scenario;
    // Without a demo-capable assistant, show the static scenario instead of waiting forever.
    scenarioFallback = setTimeout(() => {
      if (pendingIntent.value?.kind === 'scenario') { pendingIntent.value = undefined; focusScenario(scenario); }
    }, 4000);
  }
});
onUnmounted(() => {
  mediaAbort?.abort(); dataAbort?.abort();
  document.removeEventListener('scroll', onAnyScroll, { capture: true });
  if (perkTimer) clearTimeout(perkTimer);
  if (scenarioFallback) clearTimeout(scenarioFallback);
});

const headline = computed(() => props.guest || !props.user?.name ? t('home.hero.headlineGuest') : t('home.hero.headlineAuth', { name: props.user.name }));
const channels = computed(() => [
  { key: 'feishu', label: t('home.trust.feishu') },
  { key: 'dingtalk', label: t('home.trust.dingtalk') },
  { key: 'wecom', label: t('home.trust.wecom') },
]);
const templateRuntimeSpec = (item: HomeTemplate) => {
  if (item.packages.length > 0) return `pi-rpc · ${item.packages.length} mcp`;
  return 'pi-rpc · podman';
};
</script>

<template>
  <div ref="root" class="kiko-home" :class="{ 'is-guest': guest }" :data-theme="theme">
    <HomeTopBar
      active="home"
      :guest="guest"
      :theme="theme"
      :user="user"
      :workspaces="workspaces"
      :current-workspace="currentWorkspace"
      :assistant-agent-id="assistantAgentId"
      :platform-admin="platformAdmin"
      :pending-approvals="pendingApprovals"
      @toggle-theme="toggleTheme"
      @go-home="onHeaderHome"
      @go-plaza="emit('openPlaza')"
      @request-auth="emit('requestAuth', null, $event)"
      @navigate="(view, param, targetId) => go(view, param, targetId)"
      @open-assistant="emit('openAssistant')"
      @switch-workspace="emit('switchWorkspace', $event)"
      @logout="emit('logout')"
    />

    <!-- guest perk (backdrop variant only so the floating card never covers the orbiting employees) -->
    <aside v-if="guest && heroVariant === 'backdrop' && perkOpen && !scrolledPastHero" class="perk" :aria-label="t('home.perk.aria')">
      <button type="button" class="perk-close" :aria-label="t('home.perk.close')" @click="dismissPerk">✕</button>
      <p class="perk-title">{{ t('home.perk.title') }}</p>
      <div class="perk-grid">
        <div><strong>{{ t('home.perk.workspace') }}</strong><span>{{ t('home.perk.workspaceDesc') }}</span></div>
        <div><strong>{{ t('home.perk.models') }}</strong><span>{{ t('home.perk.modelsDesc') }}</span></div>
        <div><strong class="mint">{{ t('home.perk.openSource') }}</strong><span>{{ t('home.perk.openSourceDesc') }}</span></div>
      </div>
      <button type="button" class="btn-mint block" @click="dismissPerk(); emit('requestAuth', null, 'register')">{{ t('home.perk.cta') }}</button>
    </aside>

    <main>
      <!-- ================= hero ================= -->
      <section id="home-top" class="hero" :class="heroVariant === 'backdrop' ? 'is-backdrop' : 'is-orbit'">
        <div v-if="heroVariant === 'backdrop'" class="hero-backdrop" aria-hidden="true">
          <div class="hero-backdrop-art" />
          <div class="hero-backdrop-grid" />
          <div class="hero-backdrop-fade" />
        </div>
        <div v-else class="hero-tech-bg" aria-hidden="true">
          <div class="hero-dot-grid" />
          <div class="hero-radial-glow" />
        </div>
        <div class="hero-content">
          <div class="hero-eyebrow">
            <span class="eyebrow-dot" aria-hidden="true" />
            <span>{{ t('home.hero.eyebrow') }}</span>
          </div>
          <div class="wordmark" aria-hidden="true"><img src="/brand/mark.svg" alt="" /><span>HarnessRun</span></div>
          <h1>{{ headline }}</h1>
          <p class="hero-subtitle">{{ t('home.hero.subtitle') }}</p>

          <div class="composer">
            <div class="composer-input-row">
              <span class="composer-prompt" aria-hidden="true">&gt;_</span>
              <textarea
                ref="composerInput" v-model="prompt" rows="2" :aria-label="t('home.composer.aria')"
                :placeholder="t('home.composer.placeholder')" @keydown="onComposerKey"
              />
            </div>
            <div class="composer-foot">
              <span class="composer-hint">{{ t('home.composer.hint') }}</span>
              <button type="button" class="btn-mint" @click="runMatch">{{ t('home.composer.submit') }}</button>
            </div>
          </div>
          <div class="quick" role="group" :aria-label="t('home.quick.aria')">
            <button v-for="item in quickTasks" :key="item.key" type="button" class="chip-glass" @click="useQuick(item.text)">{{ item.label }}</button>
          </div>

          <div v-if="matchOpen" class="match" aria-live="polite">
            <div class="match-head">
              <strong>{{ t('home.match.title') }}</strong>
              <button type="button" class="link-muted" @click="dismissMatch">{{ t('home.match.dismiss') }}</button>
            </div>
            <p v-if="guest" class="match-note">{{ t('home.match.guestNote') }}</p>
            <p v-if="!matches.length" class="match-note">{{ t('home.match.none') }}</p>
            <ul v-else class="match-list">
              <li v-for="item in matches" :key="item.id">
                <AgentTechBadge :identity="item.key || item.id" :name="item.name" size="md" pulse />
                <div class="match-text">
                  <strong>{{ item.name }}</strong>
                  <span>{{ item.role }}</span>
                </div>
                <button type="button" class="link-muted" @click="openDrawer(item)">{{ t('home.match.view') }}</button>
                <button type="button" class="btn-ghost" @click="hire(item)">{{ guest ? t('home.match.createGuest') : t('home.match.create') }}</button>
              </li>
            </ul>
            <div class="match-foot">
              <button type="button" class="btn-mint" @click="toAssistant()">{{ guest ? t('home.match.toAssistantGuest') : t('home.match.toAssistant') }}</button>
            </div>
          </div>
        </div>
        <HomeEmployeeOrbit
          v-if="heroVariant !== 'backdrop'"
          :templates="allTemplates"
          :paused="matchOpen || authOpen"
          @preview="onOrbitPreview"
          @hire="onOrbitHire"
        />
      </section>

      <div class="container">
        <!-- ================= interactive 1:1 architecture matrix & sketch ================= -->
        <section id="home-harnesses" class="section" :aria-label="t('home.harnesses.title')">
          <HomeArchitectureMatrix :theme="theme" />
        </section>

        <!-- ================= fork & self-host developer foundation ================= -->
        <section id="home-selfhost" class="section" :aria-label="t('home.selfhost.title')">
          <div class="fork-panel">
            <div class="fork-head">
              <div class="fork-eyebrow">
                <span class="eyebrow-dot" aria-hidden="true" />
                <span>{{ t('home.selfhost.eyebrow') }}</span>
              </div>
              <h2>{{ t('home.selfhost.title') }}</h2>
              <p class="fork-desc">{{ t('home.selfhost.desc') }}</p>
            </div>

            <div class="fork-grid">
              <article class="fork-card">
                <span class="fork-tag">{{ t('home.selfhost.path1Tag') }}</span>
                <h3>{{ t('home.selfhost.path1Title') }}</h3>
                <p>{{ t('home.selfhost.path1Desc') }}</p>
                <div class="fork-chips">
                  <code>web/public/brand/</code>
                  <code>web/src/direction2/</code>
                </div>
              </article>

              <article class="fork-card">
                <span class="fork-tag">{{ t('home.selfhost.path2Tag') }}</span>
                <h3>{{ t('home.selfhost.path2Title') }}</h3>
                <p>{{ t('home.selfhost.path2Desc') }}</p>
                <div class="fork-chips">
                  <code>REST + SSE</code>
                  <code>HARNESSRUN_WEB_DIR</code>
                </div>
              </article>
            </div>

            <div class="fork-included">
              <span class="fork-included-label">{{ t('home.selfhost.includedLabel') }}</span>
              <div class="fork-included-list">
                <span>{{ t('home.selfhost.incSandbox') }}</span>
                <span>{{ t('home.selfhost.incHarness') }}</span>
                <span>{{ t('home.selfhost.incScale') }}</span>
                <span>{{ t('home.selfhost.incFailover') }}</span>
                <span>{{ t('home.selfhost.incAuth') }}</span>
                <span>{{ t('home.selfhost.incChannels') }}</span>
              </div>
            </div>

            <div class="fork-dock">
              <code class="promo-term"><span>$</span> git clone https://github.com/unrealm-ai/harnessrun.git<br /><span>$</span> cd harnessrun &amp;&amp; ./start.sh</code>
              <div class="fork-dock-actions">
                <button type="button" class="btn-mint square" @click="copyCommand">{{ t('home.selfhost.copy') }}</button>
                <a class="btn-ghost fork-link" href="https://github.com/unrealm-ai/harnessrun/blob/main/docs/forking-guide.md" target="_blank" rel="noopener noreferrer">{{ t('home.selfhost.forkGuide') }}</a>
                <a class="btn-ghost fork-link" href="https://github.com/unrealm-ai/harnessrun" target="_blank" rel="noopener noreferrer">{{ t('home.selfhost.github') }}</a>
              </div>
            </div>
          </div>
        </section>

        <!-- ================= theater ================= -->
        <div id="home-theater" class="section">
          <HomeMissionTheater ref="theater" :guest="guest" :collapsible="!guest" @run-real="runReal" />
        </div>

        <!-- ================= my team ================= -->
        <section v-if="!guest" class="section" :aria-label="t('home.myTeam.title')">
          <div class="section-head">
            <h2>{{ t('home.myTeam.title') }} <span v-if="agentsState === 'ready'" class="count">{{ t('home.myTeam.count', { count: agents.length }) }}</span></h2>
            <button type="button" class="more-link" @click="go('employees')">{{ t('home.myTeam.manage') }}</button>
          </div>
          <p v-if="agentsState === 'error'" class="state-line">{{ t('home.myTeam.loadFailed') }} <button type="button" class="link-mint" @click="retryTemplates">{{ t('common.action.retry') }}</button></p>
          <p v-else-if="agentsState === 'ready' && !agents.length" class="state-line">{{ t('home.myTeam.empty') }}</p>
          <div v-else-if="agents.length" class="rail">
            <article v-for="agent in agents" :key="agent.id" class="team-card">
              <AgentTechBadge :identity="agent.id" :name="agent.name" size="lg" :pulse="agent.enabled" />
              <div class="team-text">
                <strong>{{ agent.name }}</strong>
                <span>{{ agent.enabled ? agent.role : t('home.myTeam.disabled') }}</span>
              </div>
              <button type="button" class="btn-ghost small" :disabled="!agent.enabled" @click="go('chat', undefined, agent.id)">{{ t('home.myTeam.chat') }}</button>
            </article>
          </div>
        </section>

        <!-- ================= hot employees ================= -->
        <section v-if="hotTemplates.length" class="section" :aria-label="t('home.hot.title')">
          <div class="section-head">
            <h2>{{ t('home.hot.title') }}</h2>
            <button type="button" class="more-link" @click="emit('openPlaza')">{{ t('home.hot.viewAll') }}</button>
          </div>
          <div class="rail-wrap">
            <button type="button" class="rail-arrow left" :aria-label="t('home.hot.prev')" @click="scrollRail('home-hot-rail', -1)">‹</button>
            <div id="home-hot-rail" class="rail">
              <article v-for="item in hotTemplates" :key="item.id" class="portrait" :data-template-key="item.key || item.id" @click="onCardClick($event, item)">
                <div class="portrait-image">
                  <div class="blueprint-stage">
                    <div class="blueprint-top">
                      <AgentTechBadge :identity="item.key || item.id" :name="item.name" size="lg" pulse />
                      <span v-if="industryLabel(item)" class="portrait-chip">{{ industryLabel(item) }}</span>
                    </div>
                    <div class="blueprint-spec">{{ templateRuntimeSpec(item) }}</div>
                  </div>
                  <div class="portrait-overlay">
                    <button type="button" class="btn-mint" @click="hire(item)">{{ guest ? t('home.market.hireGuest') : t('home.market.hire') }}</button>
                  </div>
                </div>
                <strong>{{ item.name }}</strong>
                <span>{{ item.role }}</span>
              </article>
            </div>
            <button type="button" class="rail-arrow right" :aria-label="t('home.hot.next')" @click="scrollRail('home-hot-rail', 1)">›</button>
          </div>
        </section>

        <!-- ================= gallery ================= -->
        <section v-if="media.gallery.length" id="home-gallery" class="section" :aria-label="t('home.media.galleryAria')">
          <div class="section-head">
            <div>
              <h2>{{ t('home.gallery.title') }}</h2>
              <p class="section-sub">{{ t('home.gallery.sub') }}</p>
            </div>
            <button v-if="contentEditor" type="button" class="more-link" @click="openDrawer(contentEditor)">{{ t('home.gallery.hire') }}</button>
          </div>
          <div class="rail-wrap">
            <button type="button" class="rail-arrow left" :aria-label="t('home.hot.prev')" @click="scrollRail('home-gallery-rail', -1)">‹</button>
            <div id="home-gallery-rail" class="rail">
              <article v-for="item in media.gallery" :key="item.id" class="work" @click="openGalleryItem(item.template)">
                <div class="work-image"><img :src="item.src" :alt="pickText(item.title, locale)" loading="lazy" /><span class="portrait-chip">{{ t('home.gallery.sample') }}</span></div>
                <strong>{{ pickText(item.title, locale) }}</strong>
                <span>{{ pickText(item.caption, locale) }}</span>
              </article>
            </div>
            <button type="button" class="rail-arrow right" :aria-label="t('home.hot.next')" @click="scrollRail('home-gallery-rail', 1)">›</button>
          </div>
        </section>

        <!-- ================= trust / custom ================= -->
        <section v-if="guest" class="section">
          <div class="trust">
            <div class="trust-text">
              <h2>{{ t('home.trust.title') }}</h2>
              <p>{{ t('home.trust.desc') }}</p>
              <div class="channels">
                <span v-for="channel in channels" :key="channel.key" class="channel"><img :src="`/channel-logos/${channel.key}.png`" alt="" />{{ channel.label }}</span>
              </div>
            </div>
            <div class="stats">
              <div><strong class="tabular">{{ counts.skills }}</strong><span>{{ t('home.trust.skills') }}</span></div>
              <div><strong class="tabular">{{ counts.plugins }}</strong><span>{{ t('home.trust.plugins') }}</span></div>
              <div><strong class="mint">{{ t('home.trust.openSource') }}</strong><span>{{ t('home.trust.openSourceDesc') }}</span></div>
            </div>
          </div>
        </section>
        <section v-else class="section">
          <div class="custom">
            <div>
              <h2>{{ t('home.custom.title') }}</h2>
              <p>{{ t('home.custom.desc') }}</p>
            </div>
            <button type="button" class="btn-mint" @click="customEmployee">{{ t('home.custom.cta') }}</button>
          </div>
        </section>
      </div>
    </main>

    <HomeFooter :theme="theme" />

    <button v-if="scrolledPastHero" type="button" class="to-top" :aria-label="t('home.backToTop')" @click="scrollToSection('home-top')">↑</button>

    <HomeTemplateDrawer
      :template="drawerTemplate" :guest="guest" :theme="theme"
      :can-create="!guest && Boolean(drawerTemplate?.template)"
      @close="closeDrawer" @create="hire" @try="tryTemplate"
    />
  </div>
</template>

<style scoped>
.kiko-home {
  min-height: 100vh;
  min-height: 100dvh;
  background: var(--home-bg);
  color: var(--home-text);
  transition: background-color 240ms var(--home-ease), color 240ms var(--home-ease);
  font-family: var(--home-font);
  font-size: 15px;
  line-height: 1.6;
  -webkit-font-smoothing: antialiased;
}
.kiko-home :deep(button:focus-visible), .kiko-home :deep(a:focus-visible), .kiko-home :deep(textarea:focus-visible), .kiko-home :deep(input:focus-visible) { outline: 2px solid var(--home-mint); outline-offset: 2px; }
.kiko-home a { color: inherit; text-decoration: none; }
.tabular { font-variant-numeric: tabular-nums; }
.mint { color: var(--home-accent-text); }
.container { max-width: 1440px; margin: 0 auto; padding: 0 40px; }

/* buttons */
.btn-mint { display: inline-flex; align-items: center; justify-content: center; gap: 6px; height: 40px; padding: 0 20px; border-radius: 999px; background: var(--home-mint) !important; color: var(--home-on-mint) !important; font-size: 14px; font-weight: 700; white-space: nowrap; transition: background-color 160ms var(--home-ease), transform 160ms var(--home-ease); }
.btn-mint:hover { background: var(--home-mint-hover) !important; }
.btn-mint:active { transform: scale(0.98); }
.btn-mint.block { width: 100%; }
.btn-mint.square { border-radius: 10px; }
.btn-ghost { display: inline-flex; align-items: center; height: 36px; padding: 0 16px; border-radius: 999px; background: var(--home-surface-2) !important; border: 1px solid var(--home-line-3) !important; font-size: 13px; font-weight: 600; white-space: nowrap; transition: background-color 160ms var(--home-ease), color 160ms var(--home-ease), border-color 160ms var(--home-ease); }
.btn-ghost:hover:not(:disabled) { background: var(--home-mint) !important; border-color: var(--home-mint) !important; color: var(--home-on-mint) !important; }
.btn-ghost:disabled { opacity: 0.45; cursor: not-allowed; }
.btn-ghost.small { height: 32px; padding: 0 14px; }
.link-mint { color: var(--home-accent-text) !important; font-weight: 600; }
.link-muted { color: var(--home-muted) !important; font-size: 13px; }
.link-muted:hover { color: var(--home-text) !important; }
.more-link { font-size: 13px; color: var(--home-muted) !important; border-bottom: 1px solid var(--home-line-3) !important; padding-bottom: 1px !important; }
.more-link:hover { color: var(--home-text) !important; border-color: var(--home-text) !important; }

/* perk */
.perk { position: fixed; top: 74px; right: 24px; z-index: 45; width: 304px; padding: 20px; border-radius: 18px; background: radial-gradient(120% 120% at 100% 0%, var(--home-glow) 0%, var(--home-surface-3) 60%); border: 1px solid var(--home-line-2); box-shadow: 0 30px 70px -20px var(--home-shadow); display: flex; flex-direction: column; gap: 14px; animation: home-fade-in 220ms var(--home-ease); }
@keyframes home-fade-in { from { opacity: 0; transform: translateY(-8px); } to { opacity: 1; transform: none; } }
.perk-close { position: absolute; top: 12px; right: 12px; width: 28px; height: 28px; border-radius: 999px; color: var(--home-muted); font-size: 12px; }
.perk-close:hover { background: var(--home-hover); }
.perk-title { margin: 0; padding-right: 24px; font-size: 17px; font-weight: 700; line-height: 1.45; }
.perk-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; text-align: center; }
.perk-grid div { display: flex; flex-direction: column; padding: 10px 4px; border-radius: 12px; background: var(--home-surface-2); }
.perk-grid strong { font-size: 13px; }
.perk-grid span { font-size: 12px; color: var(--home-muted); }

/* hero */
.hero { position: relative; overflow: hidden; }
.hero-tech-bg { position: absolute; inset: 0; pointer-events: none; overflow: hidden; z-index: 0; }
.hero-dot-grid {
  position: absolute;
  inset: 0;
  background-image: radial-gradient(var(--home-dot-grid) 1px, transparent 1px);
  background-size: 24px 24px;
  -webkit-mask-image: radial-gradient(75% 70% at 50% 42%, #000 0%, rgba(0, 0, 0, 0.45) 60%, transparent 100%);
  mask-image: radial-gradient(75% 70% at 50% 42%, #000 0%, rgba(0, 0, 0, 0.45) 60%, transparent 100%);
}
.hero-radial-glow {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(54% 48% at 50% 38%, rgba(43, 207, 153, 0.14) 0%, rgba(43, 207, 153, 0.03) 48%, transparent 78%),
    linear-gradient(180deg, transparent 74%, var(--home-bg) 100%);
}
.hero-content { position: relative; z-index: 6; width: 100%; max-width: 820px; margin: 0 auto; padding: 0 20px; text-align: center; }
.hero-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
  padding: 5px 12px;
  border-radius: 999px;
  background: var(--home-glass-soft);
  border: 1px solid var(--home-glass-soft-line);
  font-family: var(--home-mono);
  font-size: 11.5px;
  font-weight: 500;
  letter-spacing: 0.02em;
  color: var(--home-accent-text);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
}
.eyebrow-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: var(--home-mint);
  box-shadow: 0 0 10px var(--home-mint);
}
.composer-input-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
.composer-prompt {
  flex: none;
  padding-top: 6px;
  padding-left: 4px;
  font-family: var(--home-mono);
  font-size: 14px;
  font-weight: 700;
  color: var(--home-accent-text);
  user-select: none;
}
.chip-glass::before {
  content: '$';
  font-family: var(--home-mono);
  color: var(--home-accent-text);
  margin-right: 6px;
  font-weight: 700;
}

/* 3D floating employee hero (/new) */
.hero.is-orbit {
  min-height: clamp(740px, calc(100dvh - 64px), 860px);
  padding: 20px 0 28px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}
.hero.is-orbit .hero-content {
  max-width: 656px;
  margin-top: clamp(160px, 21vh, 212px);
  padding: 8px 16px 24px;
}
.hero.is-orbit .wordmark { font-size: clamp(38px, 4vw, 50px); gap: 11px; }
.hero.is-orbit .wordmark img { width: clamp(38px, 3.8vw, 48px); }
.hero.is-orbit h1 { margin-top: 10px; font-size: clamp(19px, 1.85vw, 24px); line-height: 1.28; letter-spacing: -0.02em; }
.hero.is-orbit .composer {
  position: relative;
  margin-top: 30px;
  padding: 13px 16px;
  border-radius: 22px;
  background: var(--home-composer-float-bg);
  border-color: var(--home-composer-float-line);
  backdrop-filter: blur(28px) saturate(165%);
  -webkit-backdrop-filter: blur(28px) saturate(165%);
  box-shadow: var(--home-composer-float-shadow);
  animation: home-composer-float 6.4s ease-in-out infinite;
  transition: transform 280ms var(--home-ease), border-color 200ms var(--home-ease), box-shadow 280ms var(--home-ease);
}
.hero.is-orbit .composer::after {
  content: '';
  position: absolute;
  left: 9%;
  right: 9%;
  bottom: -24px;
  height: 22px;
  border-radius: 50%;
  pointer-events: none;
  background: var(--home-composer-underglow);
  filter: blur(12px);
  opacity: 0.9;
  animation: home-composer-shadow 6.4s ease-in-out infinite;
}
.hero.is-orbit .composer:hover,
.hero.is-orbit .composer:focus-within {
  animation-play-state: paused;
  transform: translateY(-4px);
}
.hero.is-orbit .composer:hover::after,
.hero.is-orbit .composer:focus-within::after {
  animation-play-state: paused;
}
.hero.is-orbit .composer:focus-within {
  border-color: var(--home-mint-line);
  box-shadow: 0 0 0 4px var(--home-mint-soft), var(--home-composer-float-shadow-focus);
}
@keyframes home-composer-float {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-6px); }
}
@keyframes home-composer-shadow {
  0%, 100% { transform: scaleX(1); opacity: 0.92; }
  50% { transform: scaleX(0.92); opacity: 0.56; }
}
.hero.is-orbit .composer textarea { font-size: 14.5px; line-height: 1.5; }
.hero.is-orbit .quick { margin-top: 16px; gap: 7px; }
.hero.is-orbit .chip-glass { padding: 5px 12px !important; font-size: 12px; box-shadow: 0 8px 20px -12px var(--home-shadow); backdrop-filter: blur(12px); -webkit-backdrop-filter: blur(12px); }

/* editorial backdrop hero (/new1) */
.hero.is-backdrop {
  padding: 0; min-height: clamp(580px, 76vh, 720px);
  display: flex; align-items: center; justify-content: center;
}
.hero-backdrop { position: absolute; inset: 0; pointer-events: none; overflow: hidden; }
.hero-backdrop-art {
  position: absolute; inset: -16px 0 0;
  background-image: var(--home-hero-backdrop);
  background-size: cover; background-position: center 42%; background-repeat: no-repeat;
  transition: opacity 280ms var(--home-ease);
}
.hero-backdrop-grid {
  position: absolute; inset: 0;
  background-image:
    linear-gradient(to right, var(--home-hero-grid) 1px, transparent 1px),
    linear-gradient(to bottom, var(--home-hero-grid) 1px, transparent 1px);
  background-size: 56px 56px;
  -webkit-mask-image: radial-gradient(56% 52% at 50% 44%, #000 0%, rgba(0, 0, 0, 0.35) 55%, transparent 88%);
  mask-image: radial-gradient(56% 52% at 50% 44%, #000 0%, rgba(0, 0, 0, 0.35) 55%, transparent 88%);
}
.hero-backdrop-fade {
  position: absolute; inset: 0;
  background:
    radial-gradient(52% 46% at 50% 48%, rgb(var(--home-bg-rgb) / 0.56) 0%, rgb(var(--home-bg-rgb) / 0.14) 60%, rgb(var(--home-bg-rgb) / 0) 100%),
    linear-gradient(180deg, rgb(var(--home-bg-rgb) / 0.32) 0%, rgb(var(--home-bg-rgb) / 0) 18%, rgb(var(--home-bg-rgb) / 0) 68%, rgb(var(--home-bg-rgb) / 0.72) 86%, var(--home-bg) 100%);
}
.hero.is-backdrop .hero-content {
  width: 100%; max-width: 820px; margin: 0 auto; padding: 60px 20px 68px;
}
.hero.is-backdrop .wordmark { font-size: clamp(46px, 5.8vw, 76px); }
.hero.is-backdrop h1 { margin-top: 18px; font-size: clamp(23px, 2.6vw, 32px); letter-spacing: -0.025em; }
.hero.is-backdrop .composer {
  margin-top: 28px; padding: 16px 18px;
  box-shadow: 0 28px 72px -26px var(--home-shadow), inset 0 1px 0 var(--home-composer-rim);
}
.hero.is-backdrop .quick { margin-top: 16px; }
.wordmark { display: flex; align-items: center; justify-content: center; gap: 16px; font-size: clamp(44px, 6.4vw, 84px); font-weight: 800; letter-spacing: 0.05em; line-height: 1; }
.wordmark img { width: clamp(46px, 6vw, 78px); height: auto; }
.hero h1 { margin: 16px 0 0; font-size: clamp(20px, 2.2vw, 26px); font-weight: 700; letter-spacing: -0.01em; text-wrap: balance; }
.hero-subtitle {
  margin: 10px auto 0;
  max-width: 58ch;
  font-size: 13.5px;
  line-height: 1.6;
  color: var(--home-muted);
  text-wrap: balance;
}
.composer { margin-top: 24px; padding: 14px 16px; border-radius: 24px; text-align: left; background: var(--home-glass-bg); border: 1px solid var(--home-glass-line); backdrop-filter: blur(22px) saturate(140%); -webkit-backdrop-filter: blur(22px) saturate(140%); box-shadow: 0 30px 80px -30px var(--home-shadow); transition: border-color 180ms var(--home-ease), box-shadow 180ms var(--home-ease); }
.composer:focus-within { border-color: var(--home-mint-line); box-shadow: 0 0 0 4px var(--home-mint-soft), 0 30px 80px -30px var(--home-shadow); }
.composer textarea { width: 100%; resize: none; border: 0; background: transparent; color: var(--home-text); font: inherit; font-size: 16px; line-height: 1.55; outline: none !important; padding: 4px 6px; }
.composer textarea::placeholder { color: var(--home-faint); }
.composer-foot { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-top: 8px; }
.composer-hint { font-family: var(--home-mono); font-size: 12px; color: var(--home-faint); padding-left: 6px; }
.quick { margin-top: 14px; display: flex; flex-wrap: wrap; justify-content: center; gap: 8px; }
.chip-glass { display: inline-flex; align-items: center; padding: 6px 14px !important; border-radius: 10px; font-size: 12.5px; color: var(--home-text-1); background: var(--home-glass-soft) !important; border: 1px solid var(--home-glass-soft-line) !important; transition: background-color 160ms var(--home-ease), border-color 160ms var(--home-ease), transform 160ms var(--home-ease); }
.chip-glass:hover { background: var(--home-mint-soft) !important; border-color: var(--home-mint-line) !important; transform: translateY(-1px); }
.match { margin-top: 20px; padding: 18px 20px; border-radius: 20px; text-align: left; background: var(--home-panel-bg); border: 1px solid var(--home-glass-line); box-shadow: 0 24px 60px -30px var(--home-shadow); backdrop-filter: blur(22px); -webkit-backdrop-filter: blur(22px); }
.match-head { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.match-note { margin: 6px 0 0; color: var(--home-muted); font-size: 13px; }
.match-list { margin: 12px 0 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 10px; }
.match-list li { display: flex; align-items: center; gap: 12px; padding: 10px; border-radius: 14px; background: var(--home-hover); }
.match-text { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.match-text span { color: var(--home-muted); font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.match-foot { margin-top: 14px; display: flex; justify-content: flex-end; }

/* sections */
.section { padding-bottom: 56px; scroll-margin-top: 84px; }
.section-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 20px; }
.section-head h2 { margin: 0; font-size: 22px; font-weight: 700; letter-spacing: -0.01em; }
.section-head .count { margin-left: 6px; color: var(--home-accent-text); font-size: 15px; font-weight: 600; }
.section-sub { margin: 4px 0 0; color: var(--home-muted); font-size: 14px; }
.state-line { margin: 12px 0; color: var(--home-muted); font-size: 14px; display: flex; align-items: center; gap: 10px; }

/* rails */
.rail-wrap { position: relative; }
.rail { display: flex; gap: 16px; overflow-x: auto; scroll-snap-type: x mandatory; scroll-behavior: smooth; padding-bottom: 4px; scrollbar-width: none; }
.rail::-webkit-scrollbar { display: none; }
.rail > * { flex: none; scroll-snap-align: start; }
.rail-arrow { position: absolute; top: 38%; z-index: 5; width: 40px; height: 40px; border-radius: 999px; background: var(--home-surface-1) !important; box-shadow: 0 8px 24px -12px var(--home-shadow); border: 1px solid var(--home-line-2) !important; font-size: 20px; line-height: 1; display: none; align-items: center; justify-content: center; }
.rail-arrow:hover { background: var(--home-invert-bg) !important; color: var(--home-invert-text) !important; }
.rail-arrow.left { left: -16px; }
.rail-arrow.right { right: -16px; }
@media (min-width: 768px) { .rail-arrow { display: flex; } }
.team-card { width: 300px; display: flex; align-items: center; gap: 14px; padding: 16px; border-radius: 16px; background: var(--home-surface); border: 1px solid var(--home-line); }
.team-text { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.team-text strong { font-size: 14px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.team-text span { font-size: 13px; color: var(--home-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.portrait { width: 224px; cursor: pointer; display: flex; flex-direction: column; gap: 4px; }
.portrait-image {
  position: relative;
  height: 146px;
  border-radius: 16px;
  overflow: hidden;
  background:
    radial-gradient(var(--home-dot-grid) 1px, transparent 1px) 0 0 / 16px 16px,
    var(--home-surface);
  border: 1px solid var(--home-line);
  margin-bottom: 6px;
  transition: border-color 200ms var(--home-ease), box-shadow 200ms var(--home-ease);
}
.portrait:hover .portrait-image {
  border-color: var(--home-mint-line);
  box-shadow: var(--home-card-hover-shadow);
}
.blueprint-stage {
  height: 100%;
  padding: 16px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}
.blueprint-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}
.blueprint-spec {
  font-family: var(--home-mono);
  font-size: 11px;
  color: var(--home-muted);
  background: var(--home-inset);
  border: 1px solid var(--home-line);
  border-radius: 7px;
  padding: 3px 8px;
  align-self: flex-start;
}
.portrait-chip { padding: 3px 9px; border-radius: 999px; font-size: 11px; font-weight: 600; background: var(--home-surface-2); border: 1px solid var(--home-line-2); color: var(--home-text-2); }
.portrait-overlay { position: absolute; inset: 0; display: flex; align-items: flex-end; justify-content: center; padding: 14px; background: linear-gradient(180deg, rgba(7, 11, 10, 0.08) 35%, rgba(7, 11, 10, 0.86) 100%); opacity: 0; transition: opacity 220ms var(--home-ease); }
.portrait:hover .portrait-overlay, .portrait:focus-within .portrait-overlay { opacity: 1; }
.portrait strong, .work strong { font-size: 15px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.portrait > span, .work > span { font-size: 13px; color: var(--home-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.work { width: 188px; cursor: pointer; display: flex; flex-direction: column; gap: 2px; }
.work-image { position: relative; aspect-ratio: 3 / 4; border-radius: 16px; overflow: hidden; background: var(--home-media-bg); margin-bottom: 8px; }
.work-image img { width: 100%; height: 100%; object-fit: cover; display: block; transition: transform 500ms var(--home-ease); }
.work:hover .work-image img { transform: scale(1.05); }

/* fork & self-host panel */
.fork-panel {
  display: flex;
  flex-direction: column;
  gap: 22px;
  padding: 32px;
  border-radius: 24px;
  background: radial-gradient(85% 130% at 0% 0%, var(--home-glow) 0%, var(--home-surface) 58%);
  border: 1px solid var(--home-line);
}
.fork-head {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
}
.fork-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 12px;
  border-radius: 999px;
  background: var(--home-mint-soft);
  border: 1px solid var(--home-mint-line);
  font-family: var(--home-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--home-accent-text);
}
.fork-head h2 {
  margin: 0;
  font-size: clamp(21px, 2.3vw, 28px);
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.28;
  text-wrap: balance;
}
.fork-desc {
  margin: 0;
  font-size: 14.5px;
  line-height: 1.65;
  color: var(--home-muted);
}
.fork-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
.fork-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 20px 22px;
  border-radius: 18px;
  background: var(--home-surface-2);
  border: 1px solid var(--home-line);
  transition: border-color 180ms var(--home-ease), box-shadow 180ms var(--home-ease);
}
.fork-card:hover {
  border-color: var(--home-mint-line);
  box-shadow: var(--home-card-hover-shadow);
}
.fork-tag {
  font-family: var(--home-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--home-accent-text);
}
.fork-card h3 {
  margin: 0;
  font-size: 17px;
  font-weight: 700;
  letter-spacing: -0.01em;
}
.fork-card p {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.65;
  color: var(--home-muted);
  flex: 1;
}
.fork-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 4px;
}
.fork-chips code {
  padding: 3px 9px;
  border-radius: 8px;
  background: var(--home-inset);
  border: 1px solid var(--home-line);
  font-family: var(--home-mono);
  font-size: 11.5px;
  color: var(--home-text-2);
}
.fork-included {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 14px;
  padding: 14px 16px;
  border-radius: 14px;
  background: var(--home-inset);
  border: 1px solid var(--home-line);
}
.fork-included-label {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--home-text-2);
  white-space: nowrap;
}
.fork-included-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.fork-included-list span {
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--home-surface-2);
  border: 1px solid var(--home-line);
  font-size: 12px;
  color: var(--home-text-1);
}
.fork-dock {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  padding: 16px 18px;
  border-radius: 16px;
  background: var(--home-promo);
  border: 1px solid var(--home-line);
}
.fork-dock-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}
.fork-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 38px;
  padding: 0 15px;
  border-radius: 10px;
  font-size: 13.5px;
  font-weight: 600;
  text-decoration: none;
}
.promo-term { flex: 1; min-width: 0; padding: 12px 16px; border-radius: 12px; background: var(--home-term-bg); border: 1px solid rgba(255, 255, 255, 0.1); font-family: ui-monospace, 'SF Mono', Menlo, Consolas, monospace; font-size: 13px; line-height: 1.7; color: #cfe3da; overflow-x: auto; }
.promo-term span { color: var(--home-mint); }

/* trust & custom */
.trust { display: grid; grid-template-columns: minmax(0, 7fr) minmax(0, 5fr); gap: 32px; align-items: center; padding: 40px; border-radius: 24px; background: var(--home-surface); border: 1px solid var(--home-line); }
.trust-text h2, .custom h2 { margin: 0; font-size: clamp(22px, 2.4vw, 30px); font-weight: 700; letter-spacing: -0.02em; line-height: 1.25; }
.trust-text p, .custom p { margin: 12px 0 0; max-width: 56ch; color: var(--home-muted); font-size: 15px; }
.channels { margin-top: 24px; display: flex; flex-wrap: wrap; gap: 12px; }
.channel { display: inline-flex; align-items: center; gap: 8px; height: 44px; padding: 0 16px 0 8px; border-radius: 999px; background: var(--home-surface-2); border: 1px solid var(--home-line-2); font-size: 14px; font-weight: 600; }
.channel img { width: 28px; height: 28px; padding: 2px; border-radius: 999px; background: #fff; }
.stats { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; }
.stats div { display: flex; flex-direction: column; padding: 16px; border-radius: 16px; background: var(--home-surface-2); border: 1px solid var(--home-line); }
.stats strong { font-size: clamp(20px, 1.8vw, 26px); font-weight: 800; white-space: nowrap; }
.stats span { font-size: 13px; color: var(--home-muted); }
.custom { display: flex; align-items: center; justify-content: space-between; gap: 24px; padding: 36px; border-radius: 24px; border: 1px solid var(--home-line); background: radial-gradient(90% 140% at 0% 0%, var(--home-glow) 0%, var(--home-surface) 55%); }

.to-top { position: fixed; right: 20px; bottom: 20px; z-index: 40; width: 48px; height: 48px; border-radius: 999px; background: var(--home-surface-1) !important; border: 1px solid var(--home-line-2) !important; box-shadow: 0 10px 30px -12px var(--home-shadow); font-size: 18px; }
.to-top:hover { background: var(--home-surface-2) !important; }

@media (max-width: 1119px) {
  .hero.is-orbit { min-height: 0; padding: 48px 0 36px; }
  .hero.is-orbit .hero-content { max-width: 680px; margin-top: 0; padding: 0 20px; }
  .hero.is-orbit .composer, .hero.is-orbit .composer::after { animation: none; }
}
@media (max-width: 1100px) {
  .trust { grid-template-columns: 1fr; }
}
@media (max-width: 767px) {
  .container { padding: 0 16px; }
  .hero.is-orbit { padding: 36px 0 28px; }
  .hero.is-orbit .hero-content { padding: 0 16px; }
  .hero.is-backdrop { min-height: 0; }
  .hero.is-backdrop .hero-content { margin-top: 0; padding: 48px 16px 44px; }
  .hero.is-backdrop .hero-backdrop-art { background-position: center 20%; }
  .hero.is-backdrop .hero-backdrop-fade {
    background:
      radial-gradient(88% 58% at 50% 46%, rgb(var(--home-bg-rgb) / 0.72) 0%, rgb(var(--home-bg-rgb) / 0.25) 62%, rgb(var(--home-bg-rgb) / 0) 100%),
      linear-gradient(180deg, rgb(var(--home-bg-rgb) / 0.35) 0%, rgb(var(--home-bg-rgb) / 0) 20%, rgb(var(--home-bg-rgb) / 0.82) 82%, var(--home-bg) 100%);
  }
  .composer-hint { display: none; }
  .composer-foot { justify-content: flex-end; }
  .fork-panel { padding: 22px 18px; }
  .fork-grid { grid-template-columns: 1fr; }
  .fork-dock, .custom { flex-direction: column; align-items: stretch; }
  .fork-dock-actions { justify-content: flex-start; }
  /* The header CTA already invites sign-up; a floating card would cover the first screen on phones. */
  .perk { display: none; }
  .trust, .custom { padding: 24px; }
  .portrait { width: 200px; }
  .work { width: 160px; }
  .match-list li { flex-wrap: wrap; }
}
@media (prefers-reduced-motion: reduce) {
  .perk, .hero.is-orbit .composer, .hero.is-orbit .composer::after { animation: none; }
  .portrait-avatar, .work-image img, .portrait-overlay { transition: none; }
}
</style>

<style src="./home-theme.css"></style>
