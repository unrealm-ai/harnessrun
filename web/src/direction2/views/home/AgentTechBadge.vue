<script setup lang="ts">
import { computed } from 'vue';

const props = withDefaults(
  defineProps<{
    identity?: string;
    name?: string;
    size?: 'sm' | 'md' | 'lg' | 'xl';
    pulse?: boolean;
  }>(),
  {
    identity: '',
    name: '',
    size: 'md',
    pulse: false,
  },
);

type IconVariant =
  | 'analytics'
  | 'market'
  | 'meeting'
  | 'content'
  | 'crm'
  | 'feedback'
  | 'release'
  | 'support'
  | 'finance'
  | 'sre'
  | 'legal'
  | 'ops';

interface EmblemMeta {
  variant: IconVariant;
  accent: string;
  spec: string;
}

const EMBLEM_LIST: EmblemMeta[] = [
  { variant: 'analytics', accent: '#2bcf99', spec: 'pi-rpc · sql' },
  { variant: 'market', accent: '#38bdf8', spec: 'mcp · feeds' },
  { variant: 'meeting', accent: '#a78bfa', spec: 'skills · sync' },
  { variant: 'content', accent: '#f472b6', spec: 'media · mcp' },
  { variant: 'crm', accent: '#2dd4bf', spec: 'im · webhook' },
  { variant: 'feedback', accent: '#fbbf24', spec: 'cluster · nlp' },
  { variant: 'release', accent: '#34d399', spec: 'git · podman' },
  { variant: 'support', accent: '#60a5fa', spec: 'hitl · queue' },
  { variant: 'finance', accent: '#4ade80', spec: 'sandbox · xls' },
  { variant: 'sre', accent: '#f59e0b', spec: 'trace · ops' },
  { variant: 'legal', accent: '#c084fc', spec: 'policy · doc' },
  { variant: 'ops', accent: '#22d3ee', spec: 'cron · graph' },
];

const KEY_TO_INDEX: Record<string, number> = {
  'business-analyst': 0,
  'market-reporter': 1,
  'meeting-coordinator': 2,
  'content-editor': 3,
  'customer-followup': 4,
  'feedback-analyst': 5,
  'release-assistant': 6,
  support: 7,
  finance: 8,
  sre: 9,
  legal: 10,
  ops: 11,
};

function hashString(input: string): number {
  let h = 2166136261;
  for (let i = 0; i < input.length; i += 1) {
    h ^= input.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return Math.abs(h);
}

const meta = computed<EmblemMeta>(() => {
  const key = (props.identity || '').trim().toLowerCase();
  if (key && key in KEY_TO_INDEX) return EMBLEM_LIST[KEY_TO_INDEX[key]!]!;
  for (const [k, idx] of Object.entries(KEY_TO_INDEX)) {
    if (key.includes(k)) return EMBLEM_LIST[idx]!;
  }
  const seed = key || (props.name || 'agent');
  return EMBLEM_LIST[hashString(seed) % EMBLEM_LIST.length]!;
});
</script>

<template>
  <span
    class="agent-tech-badge"
    :class="`is-${size}`"
    :style="{ '--badge-accent': meta.accent }"
    :data-variant="meta.variant"
    aria-hidden="true"
  >
    <span class="badge-grid" />
    <!-- analytics -->
    <svg v-if="meta.variant === 'analytics'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <path d="M4 19h16" />
      <rect x="6" y="11" width="3" height="6" rx="0.8" />
      <rect x="11" y="7" width="3" height="10" rx="0.8" />
      <rect x="16" y="4" width="3" height="13" rx="0.8" />
    </svg>
    <!-- market -->
    <svg v-else-if="meta.variant === 'market'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <polyline points="3 16 8 11 12 14 20 6" />
      <polyline points="15 6 20 6 20 11" />
      <line x1="3" y1="20" x2="21" y2="20" />
    </svg>
    <!-- meeting -->
    <svg v-else-if="meta.variant === 'meeting'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <circle cx="6" cy="7" r="2.5" />
      <circle cx="18" cy="7" r="2.5" />
      <circle cx="12" cy="17.5" r="2.5" />
      <path d="M8.3 8.2 10.7 15.2M15.7 8.2 13.3 15.2M8.5 7h7" />
    </svg>
    <!-- content -->
    <svg v-else-if="meta.variant === 'content'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <polygon points="12 3 20 7.5 12 12 4 7.5 12 3" />
      <polyline points="4 12.5 12 17 20 12.5" />
      <polyline points="4 17 12 21 20 17" />
    </svg>
    <!-- crm -->
    <svg v-else-if="meta.variant === 'crm'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <rect x="3.5" y="5" width="17" height="12" rx="2.5" />
      <path d="M8 10h8M8 13.5h5M9 17v3l3-3" />
    </svg>
    <!-- feedback -->
    <svg v-else-if="meta.variant === 'feedback'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <circle cx="12" cy="12" r="8.5" />
      <circle cx="12" cy="12" r="4" />
      <path d="M12 3.5V12l5.8-5.8" />
    </svg>
    <!-- release -->
    <svg v-else-if="meta.variant === 'release'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <polyline points="8 7 3 12 8 17" />
      <polyline points="16 7 21 12 16 17" />
      <line x1="13.5" y1="5" x2="10.5" y2="19" />
    </svg>
    <!-- support -->
    <svg v-else-if="meta.variant === 'support'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <path d="M12 3 19.5 6.5v5.2c0 4.6-3.1 8-7.5 9.3-4.4-1.3-7.5-4.7-7.5-9.3V6.5L12 3z" />
      <polyline points="9 12 11.2 14.2 15.5 9.8" />
    </svg>
    <!-- finance -->
    <svg v-else-if="meta.variant === 'finance'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <rect x="4" y="4" width="16" height="16" rx="2.5" />
      <path d="M4 9.5h16M9.5 9.5V20M14.5 14h2.5M14.5 17h2.5" />
    </svg>
    <!-- sre -->
    <svg v-else-if="meta.variant === 'sre'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <rect x="3.5" y="4.5" width="17" height="15" rx="2.5" />
      <polyline points="7.5 9.5 10.5 12 7.5 14.5" />
      <line x1="12.5" y1="14.5" x2="16.5" y2="14.5" />
    </svg>
    <!-- legal -->
    <svg v-else-if="meta.variant === 'legal'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <path d="M6.5 3.5h8l3.5 3.5v13.5a1 1 0 0 1-1 1h-10.5a1 1 0 0 1-1-1v-16a1 1 0 0 1 1-1z" />
      <path d="M14 3.5V7h3.5M9 11.5h6M9 15h4.5" />
    </svg>
    <!-- ops -->
    <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
      <rect x="4" y="4" width="6.5" height="6.5" rx="1.5" />
      <rect x="13.5" y="4" width="6.5" height="6.5" rx="1.5" />
      <rect x="4" y="13.5" width="6.5" height="6.5" rx="1.5" />
      <circle cx="16.75" cy="16.75" r="3.25" />
    </svg>
    <span v-if="pulse" class="badge-pulse" />
  </span>
</template>

<style scoped>
.agent-tech-badge {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  border-radius: 12px;
  color: var(--badge-accent, var(--home-mint, #2bcf99));
  background:
    radial-gradient(120% 120% at 0% 0%, color-mix(in srgb, var(--badge-accent, #2bcf99) 18%, transparent), transparent 65%),
    var(--home-inset, #090e0d);
  border: 1px solid color-mix(in srgb, var(--badge-accent, #2bcf99) 34%, var(--home-line-2, #22352f));
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.06);
  overflow: hidden;
}
.badge-grid {
  position: absolute;
  inset: 0;
  background-image: radial-gradient(color-mix(in srgb, var(--badge-accent, #2bcf99) 22%, transparent) 1px, transparent 1px);
  background-size: 8px 8px;
  opacity: 0.32;
  pointer-events: none;
}
.agent-tech-badge svg {
  position: relative;
  z-index: 1;
}
.agent-tech-badge.is-sm {
  width: 34px;
  height: 34px;
  border-radius: 10px;
}
.agent-tech-badge.is-sm svg { width: 17px; height: 17px; }
.agent-tech-badge.is-md {
  width: 44px;
  height: 44px;
  border-radius: 12px;
}
.agent-tech-badge.is-md svg { width: 21px; height: 21px; }
.agent-tech-badge.is-lg {
  width: 54px;
  height: 54px;
  border-radius: 14px;
}
.agent-tech-badge.is-lg svg { width: 25px; height: 25px; }
.agent-tech-badge.is-xl {
  width: 68px;
  height: 68px;
  border-radius: 16px;
}
.agent-tech-badge.is-xl svg { width: 31px; height: 31px; }

.badge-pulse {
  position: absolute;
  top: 5px;
  right: 5px;
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background: var(--badge-accent, #2bcf99);
  box-shadow: 0 0 8px var(--badge-accent, #2bcf99);
  z-index: 2;
}
</style>
