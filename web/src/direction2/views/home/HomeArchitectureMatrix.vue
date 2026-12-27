<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue';
import { useI18n } from '../../i18n';
import type { HomeTheme } from '../../api/home';

const props = defineProps<{
  theme: HomeTheme;
}>();

const { t } = useI18n();

type HarnessId = 'pi' | 'codex' | 'claude' | 'custom';
type SandboxId = 'podman' | 'process' | 'microvm';
type ViewMode = 'live' | 'sketch';

interface HarnessDef {
  id: HarnessId;
  name: string;
  proto: string;
}

interface SandboxDef {
  id: SandboxId;
  name: string;
  short: string;
  spec: string;
}

interface RuntimePair {
  id: string;
  harness: HarnessId;
  sandbox: SandboxId;
  task: string;
  flash: boolean;
  anim: boolean;
}

interface EngineNode {
  id: string;
  status: 'healthy' | 'down';
  pairs: RuntimePair[];
}

const HARNESS_TYPES: readonly HarnessDef[] = [
  { id: 'pi', name: 'Pi', proto: 'pi-rpc' },
  { id: 'codex', name: 'Codex', proto: 'codex-app' },
  { id: 'claude', name: 'Claude Code', proto: 'claude-rpc' },
  { id: 'custom', name: 'Custom', proto: 'adapter-v1' },
];

const SANDBOX_TYPES: readonly SandboxDef[] = [
  { id: 'podman', name: 'Rootless Podman', short: 'Podman', spec: 'non-root · cgroups' },
  { id: 'process', name: 'Local Process', short: 'Process', spec: 'fast dev · zero-docker' },
  { id: 'microvm', name: 'K8s / microVM', short: 'microVM', spec: 'kata / firecracker' },
];

const WORKLOADS = ['pytest -q', 'git diff PR', 'sql audit', 'build web', 'mcp fetch', 'xlsx calc', 'log trace', 'lint fix'] as const;

const viewMode = ref<ViewMode>('live');
const harnessFilter = ref<'mixed' | HarnessId>('mixed');
const sandboxFilter = ref<'mixed' | SandboxId>('mixed');
const generation = ref(14);
const blockedProbes = ref(0);
let pairSeq = 7;

const nodes = ref<EngineNode[]>([
  {
    id: '01',
    status: 'healthy',
    pairs: [
      { id: 'sbx-01', harness: 'pi', sandbox: 'podman', task: 'sql audit', flash: false, anim: false },
      { id: 'sbx-02', harness: 'codex', sandbox: 'podman', task: 'git diff PR', flash: false, anim: false },
    ],
  },
  {
    id: '02',
    status: 'healthy',
    pairs: [
      { id: 'sbx-03', harness: 'claude', sandbox: 'podman', task: 'log trace', flash: false, anim: false },
      { id: 'sbx-04', harness: 'pi', sandbox: 'process', task: 'pytest -q', flash: false, anim: false },
    ],
  },
  {
    id: '03',
    status: 'healthy',
    pairs: [
      { id: 'sbx-05', harness: 'custom', sandbox: 'microvm', task: 'mcp fetch', flash: false, anim: false },
      { id: 'sbx-06', harness: 'codex', sandbox: 'podman', task: 'build web', flash: false, anim: false },
    ],
  },
]);

const logs = ref<string[]>([
  '[cluster] 3 peer agent-engine instances online · 6 isolated Harness / Code Sandbox runtimes active',
  '[security] enterprise zero-trust boundary active: model keys & DB credentials stay on trusted Harness side',
  '[runtime] heterogeneous fleet ready: Pi, Codex, Claude Code, Custom × Rootless Podman, Process, microVM',
]);

let animTimer: ReturnType<typeof setTimeout> | undefined;
let probeTimer: ReturnType<typeof setTimeout> | undefined;

onUnmounted(() => {
  if (animTimer) clearTimeout(animTimer);
  if (probeTimer) clearTimeout(probeTimer);
});

const getHarness = (id: HarnessId): HarnessDef => HARNESS_TYPES.find(item => item.id === id) ?? HARNESS_TYPES[0]!;
const getSandbox = (id: SandboxId): SandboxDef => SANDBOX_TYPES.find(item => item.id === id) ?? SANDBOX_TYPES[0]!;

const healthyNodeCount = computed(() => nodes.value.filter(n => n.status === 'healthy').length);
const totalPairCount = computed(() => nodes.value.reduce((sum, n) => sum + n.pairs.length, 0));
const sketchSrc = computed(() => (
  props.theme === 'dark'
    ? '/home-media/architecture-sketch-dark.jpg'
    : '/home-media/architecture-sketch-light.jpg'
));

const fanoutPaths = computed(() => {
  const count = nodes.value.length;
  return nodes.value.map((node, index) => {
    const x = ((index + 0.5) / count) * 900;
    return {
      id: node.id,
      x,
      d: `M 450 2 C 450 18, ${x.toFixed(1)} 16, ${x.toFixed(1)} 34`,
      healthy: node.status === 'healthy',
    };
  });
});

function pushLog(line: string) {
  logs.value = [line, ...logs.value.slice(0, 2)];
}

function scheduleClearAnim() {
  if (animTimer) clearTimeout(animTimer);
  animTimer = setTimeout(() => {
    for (const node of nodes.value) {
      for (const pair of node.pairs) pair.anim = false;
    }
  }, 420);
}

function selectFleetHarness(mode: 'mixed' | HarnessId) {
  harnessFilter.value = mode;
  let idx = 0;
  for (const node of nodes.value) {
    for (const pair of node.pairs) {
      pair.harness = mode === 'mixed' ? HARNESS_TYPES[idx % HARNESS_TYPES.length]!.id : mode;
      pair.anim = true;
      idx += 1;
    }
  }
  pushLog(
    mode === 'mixed'
      ? '[swap:harness] restored mixed fleet (Pi, Codex, Claude Code, Custom running side-by-side)'
      : `[swap:harness] switched active runtimes to ${getHarness(mode).name} (${getHarness(mode).proto}) · isolated Code Sandboxes preserved`,
  );
  scheduleClearAnim();
}

function selectFleetSandbox(mode: 'mixed' | SandboxId) {
  sandboxFilter.value = mode;
  const mix: readonly SandboxId[] = ['podman', 'podman', 'podman', 'process', 'microvm', 'podman'];
  let idx = 0;
  for (const node of nodes.value) {
    for (const pair of node.pairs) {
      pair.sandbox = mode === 'mixed' ? mix[idx % mix.length]! : mode;
      pair.anim = true;
      idx += 1;
    }
  }
  pushLog(
    mode === 'mixed'
      ? '[swap:sandbox] restored mixed Code Sandbox drivers (Rootless Podman, Local Process, microVM)'
      : `[swap:sandbox] switched Code Sandboxes to ${getSandbox(mode).name} (${getSandbox(mode).spec})`,
  );
  scheduleClearAnim();
}

function cyclePairHarness(nodeId: string, pair: RuntimePair) {
  const currentIdx = HARNESS_TYPES.findIndex(item => item.id === pair.harness);
  const next = HARNESS_TYPES[(currentIdx + 1) % HARNESS_TYPES.length]!;
  pair.harness = next.id;
  pair.anim = true;
  harnessFilter.value = 'mixed';
  pushLog(`[pair:${pair.id}] hot-swapped Harness to ${next.name} on agent-engine #${nodeId} · paired ${getSandbox(pair.sandbox).name} preserved`);
  scheduleClearAnim();
}

function cyclePairSandbox(nodeId: string, pair: RuntimePair) {
  const currentIdx = SANDBOX_TYPES.findIndex(item => item.id === pair.sandbox);
  const next = SANDBOX_TYPES[(currentIdx + 1) % SANDBOX_TYPES.length]!;
  pair.sandbox = next.id;
  pair.anim = true;
  sandboxFilter.value = 'mixed';
  pushLog(`[pair:${pair.id}] switched Code Sandbox to ${next.name} (${next.spec}) on agent-engine #${nodeId}`);
  scheduleClearAnim();
}

function dispatchPair() {
  const healthy = nodes.value.filter(n => n.status === 'healthy');
  if (!healthy.length) return;
  healthy.sort((a, b) => a.pairs.length - b.pairs.length);
  const target = healthy[0]!;
  if (target.pairs.length >= 4) {
    pushLog('[dispatch] all nodes at demo cap (4 instances/node) · click "+ Scale Engine" to add a peer node');
    return;
  }
  const id = `sbx-${String(pairSeq).padStart(2, '0')}`;
  const hId: HarnessId = harnessFilter.value === 'mixed' ? HARNESS_TYPES[pairSeq % HARNESS_TYPES.length]!.id : harnessFilter.value;
  const sId: SandboxId = sandboxFilter.value === 'mixed' ? SANDBOX_TYPES[pairSeq % SANDBOX_TYPES.length]!.id : sandboxFilter.value;
  const task = WORKLOADS[pairSeq % WORKLOADS.length]!;
  pairSeq += 1;
  target.pairs.push({ id, harness: hId, sandbox: sId, task, flash: false, anim: true });
  pushLog(`[dispatch] spawned isolated runtime (${getHarness(hId).name} / ${id}:${getSandbox(sId).short}) on agent-engine #${target.id}`);
  scheduleClearAnim();
}

function scaleEngine() {
  if (nodes.value.length >= 6) {
    nodes.value = nodes.value.slice(0, 3);
    for (const node of nodes.value) node.status = 'healthy';
    pushLog('[scale] reset cluster back to 3 peer agent-engine instances');
    return;
  }
  const nextNum = String(nodes.value.length + 1).padStart(2, '0');
  const idA = `sbx-${String(pairSeq++).padStart(2, '0')}`;
  const idB = `sbx-${String(pairSeq++).padStart(2, '0')}`;
  const hA: HarnessId = harnessFilter.value === 'mixed' ? HARNESS_TYPES[pairSeq % HARNESS_TYPES.length]!.id : harnessFilter.value;
  const hB: HarnessId = harnessFilter.value === 'mixed' ? HARNESS_TYPES[(pairSeq + 1) % HARNESS_TYPES.length]!.id : harnessFilter.value;
  const sA: SandboxId = sandboxFilter.value === 'mixed' ? 'podman' : sandboxFilter.value;
  const sB: SandboxId = sandboxFilter.value === 'mixed' ? 'microvm' : sandboxFilter.value;
  nodes.value.push({
    id: nextNum,
    status: 'healthy',
    pairs: [
      { id: idA, harness: hA, sandbox: sA, task: WORKLOADS[pairSeq % WORKLOADS.length]!, flash: false, anim: true },
      { id: idB, harness: hB, sandbox: sB, task: WORKLOADS[(pairSeq + 2) % WORKLOADS.length]!, flash: false, anim: true },
    ],
  });
  pushLog(`[scale:out] agent-engine #${nextNum} registered · dispatched 2 isolated runtimes (${idA}, ${idB})`);
  scheduleClearAnim();
}

function simulateFailover() {
  const healthy = nodes.value.filter(n => n.status === 'healthy');
  if (healthy.length <= 1) {
    for (const node of nodes.value) node.status = 'healthy';
    pushLog('[recovery] all peer agent-engine instances back online');
    return;
  }
  const victim = healthy[0]!;
  const peers = healthy.slice(1);
  victim.status = 'down';
  const moved = victim.pairs.splice(0, victim.pairs.length);
  moved.forEach((pair, idx) => {
    pair.anim = true;
    peers[idx % peers.length]!.pairs.push(pair);
  });
  generation.value += 1;
  pushLog(`[failover] agent-engine #${victim.id} fenced (gen g-${generation.value}) · ${moved.length} isolated runtimes resumed on healthy peers`);
  scheduleClearAnim();
}

function testIsolation() {
  blockedProbes.value += 1;
  for (const node of nodes.value) {
    if (node.status === 'healthy') {
      for (const pair of node.pairs) pair.flash = true;
    }
  }
  pushLog('[security] BLOCKED cross-boundary probe inside Code Sandbox · API keys, DB creds and sibling sandboxes untouched');
  if (probeTimer) clearTimeout(probeTimer);
  probeTimer = setTimeout(() => {
    for (const node of nodes.value) {
      for (const pair of node.pairs) pair.flash = false;
    }
  }, 700);
}
</script>

<template>
  <div class="arch-matrix" data-testid="home-arch-matrix">
    <!-- Header & View Mode Switcher -->
    <div class="arch-head">
      <div class="arch-head-copy">
        <span class="arch-eyebrow">{{ t('home.harnesses.eyebrow') }}</span>
        <h2>{{ t('home.harnesses.title') }}</h2>
        <p>{{ t('home.harnesses.sub') }}</p>
      </div>
      <div class="arch-head-right">
        <div class="arch-mode-tabs" role="tablist" :aria-label="t('home.arch.modeAria')">
          <button
            type="button"
            role="tab"
            class="arch-mode-tab"
            :aria-selected="viewMode === 'live'"
            @click="viewMode = 'live'"
          >
            {{ t('home.arch.tabLive') }}
          </button>
          <button
            type="button"
            role="tab"
            class="arch-mode-tab"
            :aria-selected="viewMode === 'sketch'"
            @click="viewMode = 'sketch'"
          >
            {{ t('home.arch.tabSketch') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Mode 1: Interactive Live 1:1 Runtime Topology -->
    <div v-if="viewMode === 'live'" class="arch-live">
      <!-- Control Bar -->
      <div class="arch-controls">
        <div class="ctrl-group">
          <span class="ctrl-label is-mint">{{ t('home.arch.harnessLabel') }}</span>
          <div class="ctrl-pills">
            <button
              type="button"
              class="ctrl-pill"
              :class="{ 'is-active': harnessFilter === 'mixed' }"
              @click="selectFleetHarness('mixed')"
            >
              {{ t('home.arch.mixed') }}
            </button>
            <button
              v-for="item in HARNESS_TYPES"
              :key="item.id"
              type="button"
              class="ctrl-pill"
              :class="{ 'is-active': harnessFilter === item.id }"
              @click="selectFleetHarness(item.id)"
            >
              {{ item.name }}
            </button>
          </div>
        </div>

        <div class="ctrl-group">
          <span class="ctrl-label is-amber">{{ t('home.arch.sandboxLabel') }}</span>
          <div class="ctrl-pills">
            <button
              type="button"
              class="ctrl-pill is-amber"
              :class="{ 'is-active': sandboxFilter === 'mixed' }"
              @click="selectFleetSandbox('mixed')"
            >
              {{ t('home.arch.mixed') }}
            </button>
            <button
              v-for="item in SANDBOX_TYPES"
              :key="item.id"
              type="button"
              class="ctrl-pill is-amber"
              :class="{ 'is-active': sandboxFilter === item.id }"
              @click="selectFleetSandbox(item.id)"
            >
              {{ item.name }}
            </button>
          </div>
        </div>

        <div class="ctrl-group ctrl-actions">
          <span class="ctrl-label">{{ t('home.arch.actionsLabel') }}</span>
          <div class="ctrl-pills">
            <button type="button" class="action-pill is-primary" @click="dispatchPair">{{ t('home.arch.dispatchPair') }}</button>
            <button type="button" class="action-pill" @click="scaleEngine">{{ t('home.arch.scaleEngine') }}</button>
            <button type="button" class="action-pill" @click="simulateFailover">{{ t('home.arch.failover') }}</button>
            <button type="button" class="action-pill is-warn" @click="testIsolation">{{ t('home.arch.testIsolation') }}</button>
          </div>
        </div>
      </div>

      <!-- Topology Stage -->
      <div class="topo-stage">
        <!-- Control Plane Bar -->
        <div class="cp-bar">
          <div class="cp-nodes">
            <span class="cp-chip"><span class="live-dot" aria-hidden="true" />backend × N</span>
            <span class="cp-chip"><span class="live-dot is-cyan" aria-hidden="true" />event-hub (HA)</span>
            <span class="cp-chip is-muted">PostgreSQL · S3 / NFS</span>
          </div>
          <div class="cp-metrics">
            <span>{{ t('home.arch.statEngines') }} <strong class="mint">{{ healthyNodeCount }}/{{ nodes.length }}</strong></span>
            <span>{{ t('home.arch.statPairs') }} <strong>{{ totalPairCount }}</strong></span>
            <span>Gen <strong>g-{{ generation }}</strong></span>
            <span>{{ t('home.arch.statBlocked') }} <strong class="amber">{{ blockedProbes }}</strong></span>
          </div>
        </div>

        <!-- Animated Fan-out Connector -->
        <div class="fanout-wrap" aria-hidden="true">
          <svg class="fanout-svg" viewBox="0 0 900 36" preserveAspectRatio="none">
            <g v-for="line in fanoutPaths" :key="line.id">
              <path
                :d="line.d"
                fill="none"
                :class="line.healthy ? 'fanout-line is-healthy' : 'fanout-line is-down'"
              />
              <circle
                :cx="line.x"
                cy="33"
                r="3"
                :class="line.healthy ? 'fanout-dot is-healthy' : 'fanout-dot is-down'"
              />
            </g>
          </svg>
        </div>

        <!-- Peer Agent Engine Multi-Instance Cards -->
        <div class="engines-grid" :class="{ 'is-expanded': nodes.length >= 4 }">
          <article
            v-for="(node, nodeIdx) in nodes"
            :key="node.id"
            class="engine-card"
            :class="{ 'is-down': node.status !== 'healthy' }"
            data-testid="arch-engine-node"
          >
            <header class="engine-head">
              <div class="engine-title">
                <span class="live-dot" :class="{ 'is-down': node.status !== 'healthy' }" aria-hidden="true" />
                <strong>agent-engine #{{ node.id }}</strong>
              </div>
              <span class="engine-badge" :class="{ 'is-down': node.status !== 'healthy' }">
                {{ node.status !== 'healthy' ? 'FENCED · LOST' : t('home.arch.pairsCount', { count: node.pairs.length }) }}
              </span>
            </header>

            <div class="pairs-stack">
              <div v-if="!node.pairs.length" class="pairs-empty">
                {{ node.status !== 'healthy' ? t('home.arch.migratedOut') : t('home.arch.idleNode') }}
              </div>

              <div
                v-for="(pair, pairIdx) in node.pairs"
                :key="pair.id"
                class="pair-row"
                :class="{ 'is-swapping': pair.anim }"
                data-testid="arch-runtime-pair"
              >
                <!-- Left: Swappable Harness -->
                <button
                  type="button"
                  class="chamber is-harness"
                  :title="t('home.arch.swapHarnessTitle')"
                  @click="cyclePairHarness(node.id, pair)"
                >
                  <span class="chamber-name">{{ getHarness(pair.harness).name }}</span>
                  <span class="chamber-sub">{{ getHarness(pair.harness).proto }}</span>
                </button>

                <!-- Center: 1:1 Security Isolation Wall + Scoped RPC Pulse -->
                <div class="iso-bridge" :title="t('home.arch.isolationTitle')">
                  <div class="bridge-track">
                    <span
                      v-if="node.status === 'healthy'"
                      class="bridge-pulse"
                      :style="{ animationDelay: `${(nodeIdx * 0.4 + pairIdx * 0.65).toFixed(2)}s` }"
                    />
                  </div>
                  <span class="iso-wall" :class="{ 'is-flashing': pair.flash }" aria-hidden="true" />
                  <span class="iso-glyph" :class="{ 'is-flashing': pair.flash }" aria-hidden="true">
                    <svg v-if="pair.flash" width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round">
                      <path d="M18 6 6 18M6 6l12 12" />
                    </svg>
                    <svg v-else width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
                      <path d="M12 3 19 6.5v5c0 4.3-2.9 7.5-7 8.8-4.1-1.3-7-4.5-7-8.8v-5L12 3z" />
                    </svg>
                  </span>
                </div>

                <!-- Right: Dedicated Isolated Code Sandbox -->
                <button
                  type="button"
                  class="chamber is-sandbox"
                  :title="t('home.arch.swapSandboxTitle')"
                  @click="cyclePairSandbox(node.id, pair)"
                >
                  <span class="sandbox-top">
                    <span class="chamber-name">{{ pair.id }}</span>
                    <span class="sandbox-driver">{{ getSandbox(pair.sandbox).short }}</span>
                  </span>
                  <span class="chamber-sub">$ {{ pair.task }}</span>
                </button>
              </div>
            </div>
          </article>
        </div>

        <!-- Telemetry Strip -->
        <div class="telemetry-bar">
          <div class="telemetry-head">
            <span>{{ t('home.arch.telemetryTitle') }}</span>
            <span>{{ t('home.arch.telemetryHint') }}</span>
          </div>
          <div class="telemetry-lines">
            <div v-for="(line, idx) in logs" :key="`${idx}-${line}`" :class="{ 'is-latest': idx === 0 }">{{ line }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Mode 2: Full Hand-Drawn Architecture Sketch -->
    <div v-else class="arch-sketch-panel">
      <figure class="sketch-frame">
        <img :src="sketchSrc" :alt="t('home.arch.sketchAlt')" loading="lazy" />
        <figcaption>{{ t('home.arch.sketchCaption') }}</figcaption>
      </figure>
    </div>
  </div>
</template>

<style scoped>
.arch-matrix {
  padding: 28px 30px;
  border-radius: 22px;
  background:
    radial-gradient(62% 95% at 0% 0%, rgba(43, 207, 153, 0.09) 0%, transparent 62%),
    var(--home-surface);
  border: 1px solid var(--home-line);
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.arch-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
}
.arch-head-copy {
  display: flex;
  flex-direction: column;
  gap: 5px;
  max-width: 760px;
}
.arch-eyebrow {
  font-family: var(--home-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--home-accent-text);
}
.arch-head h2 {
  margin: 0;
  font-size: clamp(19px, 1.9vw, 24px);
  font-weight: 700;
  letter-spacing: -0.02em;
}
.arch-head p {
  margin: 0;
  font-size: 14px;
  color: var(--home-muted);
}

.arch-mode-tabs {
  display: inline-flex;
  padding: 3px;
  gap: 3px;
  border-radius: 999px;
  background: var(--home-inset);
  border: 1px solid var(--home-line);
}
.arch-mode-tab {
  height: 32px;
  padding: 0 14px !important;
  border-radius: 999px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--home-muted);
  white-space: nowrap;
  transition: background-color 160ms var(--home-ease), color 160ms var(--home-ease);
}
.arch-mode-tab:hover { color: var(--home-text); }
.arch-mode-tab[aria-selected='true'] {
  background: var(--home-mint) !important;
  color: var(--home-on-mint) !important;
}

/* Controls */
.arch-controls {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
.ctrl-group {
  padding: 12px 14px;
  border-radius: 14px;
  background: var(--home-inset);
  border: 1px solid var(--home-line);
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.ctrl-label {
  font-family: var(--home-mono);
  font-size: 11px;
  font-weight: 600;
  color: var(--home-text-2);
}
.ctrl-label.is-mint { color: var(--home-accent-text); }
.ctrl-label.is-amber { color: var(--home-amber-text); }
.ctrl-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.ctrl-pill,
.action-pill {
  height: 26px;
  padding: 0 9px !important;
  border-radius: 8px;
  font-family: var(--home-mono);
  font-size: 11.5px;
  font-weight: 500;
  color: var(--home-text-2);
  background: var(--home-surface);
  border: 1px solid var(--home-line) !important;
  white-space: nowrap;
  transition: border-color 150ms var(--home-ease), background-color 150ms var(--home-ease), color 150ms var(--home-ease);
}
.ctrl-pill:hover,
.action-pill:hover {
  border-color: var(--home-mint-line) !important;
  color: var(--home-text);
}
.ctrl-pill.is-active {
  background: var(--home-mint) !important;
  border-color: var(--home-mint) !important;
  color: var(--home-on-mint) !important;
  font-weight: 700;
}
.ctrl-pill.is-amber:hover {
  border-color: var(--home-amber-line) !important;
}
.ctrl-pill.is-amber.is-active {
  background: var(--home-amber) !important;
  border-color: var(--home-amber) !important;
  color: #090d0c !important;
  font-weight: 700;
}
.action-pill.is-primary {
  background: var(--home-mint-soft) !important;
  border-color: var(--home-mint-line) !important;
  color: var(--home-accent-text) !important;
  font-weight: 600;
}
.action-pill.is-primary:hover {
  background: var(--home-mint) !important;
  color: var(--home-on-mint) !important;
}
.action-pill.is-warn {
  color: var(--home-amber-text);
  border-color: var(--home-amber-line) !important;
}
.action-pill.is-warn:hover {
  background: var(--home-chip-amber-bg) !important;
}

/* Topology Stage */
.topo-stage {
  margin-top: 12px;
  padding: 16px;
  border-radius: 16px;
  background:
    radial-gradient(var(--home-dot-grid) 1px, transparent 1px) 0 0 / 18px 18px,
    var(--home-inset);
  border: 1px solid var(--home-line);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cp-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 12px;
  background: var(--home-surface);
  border: 1px solid var(--home-line);
}
.cp-nodes {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.cp-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 8px;
  background: var(--home-inset);
  border: 1px solid var(--home-line);
  font-family: var(--home-mono);
  font-size: 11.5px;
  color: var(--home-text-1);
}
.cp-chip.is-muted { color: var(--home-muted); }
.cp-metrics {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  font-family: var(--home-mono);
  font-size: 11.5px;
  color: var(--home-muted);
}
.cp-metrics strong { color: var(--home-text); }
.cp-metrics .mint { color: var(--home-accent-text); }
.cp-metrics .amber { color: var(--home-amber-text); }

.live-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: var(--home-mint);
  box-shadow: 0 0 8px var(--home-mint);
  flex: none;
  animation: arch-pulse 1.9s ease-in-out infinite;
}
.live-dot.is-cyan {
  background: var(--home-cyan);
  box-shadow: 0 0 8px var(--home-cyan);
}
.live-dot.is-down {
  background: var(--home-danger);
  box-shadow: none;
  animation: none;
}

/* Fanout SVG */
.fanout-wrap { height: 32px; width: 100%; }
.fanout-svg { width: 100%; height: 32px; display: block; }
.fanout-line {
  stroke-width: 2;
  stroke-dasharray: 6 8;
}
.fanout-line.is-healthy {
  stroke: var(--home-mint);
  opacity: 0.8;
  animation: arch-dash 1.15s linear infinite;
}
.fanout-line.is-down {
  stroke: var(--home-danger);
  opacity: 0.4;
}
.fanout-dot.is-healthy { fill: var(--home-mint); }
.fanout-dot.is-down { fill: var(--home-danger); }

/* Peer Agent Engine Grid */
.engines-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
.engines-grid.is-expanded {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}
.engine-card {
  padding: 12px;
  border-radius: 14px;
  background: var(--home-surface);
  border: 1px solid var(--home-line);
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: border-color 180ms var(--home-ease), opacity 180ms var(--home-ease);
}
.engine-card:hover { border-color: var(--home-mint-line); }
.engine-card.is-down {
  border-color: var(--home-danger-line);
  opacity: 0.62;
}
.engine-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--home-divider);
}
.engine-title {
  display: flex;
  align-items: center;
  gap: 7px;
  font-family: var(--home-mono);
  font-size: 12px;
  color: var(--home-text);
}
.engine-badge {
  font-family: var(--home-mono);
  font-size: 10.5px;
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--home-inset);
  border: 1px solid var(--home-line);
  color: var(--home-muted);
}
.engine-badge.is-down {
  color: var(--home-danger);
  border-color: var(--home-danger-line);
}

/* 1:1 Pairs */
.pairs-stack {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.pairs-empty {
  padding: 14px 10px;
  border-radius: 10px;
  border: 1px dashed var(--home-line);
  text-align: center;
  font-family: var(--home-mono);
  font-size: 11.5px;
  color: var(--home-muted);
}
.pair-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 30px minmax(0, 1.15fr);
  align-items: stretch;
  gap: 4px;
  padding: 5px;
  border-radius: 11px;
  background: var(--home-inset);
  border: 1px solid var(--home-line);
}
.pair-row.is-swapping {
  animation: arch-swap 340ms var(--home-ease);
}

.chamber {
  min-width: 0;
  padding: 7px 9px !important;
  border-radius: 8px;
  background: var(--home-surface) !important;
  border: 1px solid var(--home-line) !important;
  display: flex;
  flex-direction: column;
  gap: 2px;
  text-align: left;
  transition: border-color 160ms var(--home-ease), transform 160ms var(--home-ease);
}
.chamber.is-harness:hover {
  border-color: var(--home-mint-line) !important;
}
.chamber.is-sandbox {
  border-style: dashed !important;
}
.chamber.is-sandbox:hover {
  border-color: var(--home-amber-line) !important;
}
.chamber-name {
  font-family: var(--home-mono);
  font-size: 11.5px;
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chamber.is-harness .chamber-name { color: var(--home-accent-text); }
.chamber.is-sandbox .chamber-name { color: var(--home-amber-text); }
.sandbox-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 4px;
}
.sandbox-driver {
  font-family: var(--home-mono);
  font-size: 10px;
  color: var(--home-muted);
  flex: none;
}
.chamber-sub {
  font-family: var(--home-mono);
  font-size: 10.5px;
  color: var(--home-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 1:1 Isolation Wall & Scoped RPC Pulse */
.iso-bridge {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}
.bridge-track {
  position: relative;
  width: 100%;
  height: 1px;
  background: var(--home-line-2);
  overflow: hidden;
}
.bridge-pulse {
  position: absolute;
  top: 50%;
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background: var(--home-mint);
  box-shadow: 0 0 8px var(--home-mint);
  transform: translateY(-50%);
  animation: arch-packet 1.9s ease-in-out infinite;
}
.iso-wall {
  position: absolute;
  top: 2px;
  bottom: 2px;
  width: 3px;
  border-radius: 999px;
  background-image: repeating-linear-gradient(
    180deg,
    var(--home-amber) 0px,
    var(--home-amber) 4px,
    transparent 4px,
    transparent 8px
  );
  opacity: 0.78;
}
.iso-wall.is-flashing {
  background: var(--home-danger);
  box-shadow: 0 0 0 5px rgba(255, 107, 107, 0.28);
}
.iso-glyph {
  position: relative;
  z-index: 2;
  padding: 0 3px;
  border-radius: 4px;
  background: var(--home-inset);
  font-family: var(--home-mono);
  font-size: 11px;
  font-weight: 700;
  color: var(--home-amber-text);
  line-height: 1.2;
}
.iso-glyph.is-flashing {
  color: var(--home-danger);
}

/* Telemetry Strip */
.telemetry-bar {
  padding: 10px 12px;
  border-radius: 12px;
  background: var(--home-surface);
  border: 1px solid var(--home-line);
  font-family: var(--home-mono);
  font-size: 11.5px;
}
.telemetry-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 6px;
  margin-bottom: 6px;
  border-bottom: 1px solid var(--home-divider);
  color: var(--home-muted);
  font-size: 10.5px;
}
.telemetry-lines {
  display: flex;
  flex-direction: column;
  gap: 3px;
  color: var(--home-muted);
}
.telemetry-lines div {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.telemetry-lines .is-latest {
  color: var(--home-text-1);
}

/* Sketch Mode */
.arch-sketch-panel {
  border-radius: 16px;
  background: var(--home-inset);
  border: 1px solid var(--home-line);
  padding: 14px;
}
.sketch-frame {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sketch-frame img {
  width: 100%;
  height: auto;
  display: block;
  border-radius: 12px;
  border: 1px solid var(--home-line);
}
.sketch-frame figcaption {
  font-family: var(--home-mono);
  font-size: 12px;
  color: var(--home-muted);
  text-align: center;
}

@keyframes arch-pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.45; transform: scale(0.84); }
}
@keyframes arch-dash {
  to { stroke-dashoffset: -28; }
}
@keyframes arch-packet {
  0% { left: 2%; opacity: 0; }
  18% { opacity: 1; }
  82% { opacity: 1; }
  100% { left: 86%; opacity: 0; }
}
@keyframes arch-swap {
  0% { opacity: 0.25; transform: translateY(-4px) scale(0.97); }
  100% { opacity: 1; transform: none; }
}

@media (max-width: 1120px) {
  .arch-controls,
  .engines-grid {
    grid-template-columns: 1fr;
  }
  .engines-grid.is-expanded {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 767px) {
  .arch-matrix { padding: 20px; }
  .topo-stage { padding: 12px; }
  .fanout-wrap { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  .live-dot,
  .fanout-line,
  .bridge-pulse,
  .pair-row.is-swapping {
    animation: none;
  }
}
</style>
